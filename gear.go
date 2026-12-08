package names

import (
	"context"
	_ "embed"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/ZhijieGears/address"
	addressgen "github.com/ZhijieGears/address/gen"
	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/lexical"
	lexicalgen "github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/names/gen"
	"github.com/ZhijieGears/names/ops"
)

//go:embed gear.yaml
var Manifest []byte

// loaded is what a load unit built from a data package, or datapack.ErrMissing when the package is not installed:
// an operation that needs it answers gear.data_missing (launchpad docs/platform/gears.md section 3.3).
type loaded[T any] struct {
	v       T
	missing error
}

type Gear struct {
	now      func() time.Time
	surnames func() (loaded[*datapack.Pack], error)
	forms    func() (loaded[*datapack.Pack], error)
	lexical  func() (*lexical.Gear, error)
	address  func() (*address.Gear, error)
}

var _ gen.Handler = (*Gear)(nil)

func packUnit(units *gearkit.Units, data *datapack.Set, name string) func() (loaded[*datapack.Pack], error) {
	return gearkit.Unit(units, name, func() (loaded[*datapack.Pack], error) {
		p, err := data.Get(name)
		if errors.Is(err, datapack.ErrMissing) {
			return loaded[*datapack.Pack]{missing: err}, nil
		}
		return loaded[*datapack.Pack]{v: p}, err
	})
}

func get(load func() (loaded[*datapack.Pack], error)) (*datapack.Pack, error) {
	l, err := load()
	if err != nil {
		return nil, err
	}
	return l.v, l.missing
}

// New builds the Gear on the data installed in dataDir. Its load units (launchpad docs/platform/performance.md
// section 2) are the data packages surnames and legalforms, and the Gears of gear.yaml needs (launchpad
// docs/platform/gears.md section 2.2), each opened on its own directory and config, which c.Need gives: lexical,
// which reads names in Latin letters, and address, which reads the regions of Chinese company names; all at
// start-up unless the config makes them lazy.
func New(dataDir string, c gearkit.Config) (*Gear, *gearkit.Units, error) {
	units := gearkit.NewUnits(c)
	data, err := units.Data(dataDir, Manifest)
	if err != nil {
		return nil, nil, err
	}
	g := &Gear{
		now:      time.Now,
		surnames: packUnit(units, data, "surnames"),
		forms:    packUnit(units, data, "legalforms"),
	}
	lexDir, lexConfig, err := c.Need("lexical")
	if err != nil {
		return nil, nil, err
	}
	g.lexical = gearkit.Unit(units, "lexical", func() (*lexical.Gear, error) {
		lx, _, err := lexical.New(lexDir, lexConfig)
		return lx, err
	})
	addrDir, addrConfig, err := c.Need("address")
	if err != nil {
		return nil, nil, err
	}
	g.address = gearkit.Unit(units, "address", func() (*address.Gear, error) {
		a, _, err := address.New(addrDir, addrConfig)
		return a, err
	})
	if err := units.Start(); err != nil {
		return nil, nil, err
	}
	return g, units, nil
}

func Open(dataDir string, c gearkit.Config) (http.Handler, error) {
	g, _, err := New(dataDir, c)
	if err != nil {
		return nil, err
	}
	return Handler(g)
}

func Handler(g *Gear) (http.Handler, error) {
	return gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
}

func (g *Gear) ParsePersonNames(ctx context.Context, req *gen.PersonRequest) (*gen.ParsePersonNamesOK, error) {
	p, err := get(g.surnames)
	if err != nil {
		return nil, err
	}
	sn := ops.SurnamePack{Pack: p}
	persons := make([]ops.Person, len(req.Values))
	for i, v := range req.Values {
		persons[i] = ops.ParsePerson(v, req.Language.Value, sn)
	}
	if req.Reading.Or(false) {
		lx, err := g.lexical()
		if err != nil {
			return nil, err
		}
		if err := ops.Read(persons, sn, lexicalReader{ctx, lx}, req.Tones.Or(true)); err != nil {
			return nil, err
		}
	}
	out := &gen.ParsePersonNamesOK{SurnamesVersion: p.Meta.Version, Stale: g.stale(p), Results: make([]gen.PersonName, len(persons))}
	for i, x := range persons {
		out.Results[i] = personOf(x)
	}
	return out, nil
}

func (g *Gear) stale(p *datapack.Pack) bool { return p.Meta.Updates != "" && p.Stale(g.now()) }

func personOf(x ops.Person) gen.PersonName {
	order := gen.PersonNameOrderGivenFirst
	if x.FamilyLast {
		order = gen.PersonNameOrderFamilyFirst
	}
	out := gen.PersonName{
		Language: x.Language, Order: order, Titles: x.Titles, Given: x.Given, Family: x.Family,
		Surnames: nonNil(x.Surnames), Suffixes: x.Suffixes, Problems: make([]gen.PersonProblem, len(x.Problems)),
		Middle: opt(x.Middle), Particle: opt(x.Particle), Patronymic: opt(x.Patronymic), Kunya: opt(x.Kunya),
	}
	for i, p := range x.Problems {
		out.Problems[i] = gen.PersonProblem(p)
	}
	if x.Reading != nil {
		out.Reading = gen.NewOptReading(gen.Reading{Text: x.Reading.Text, Family: opt(x.Reading.Family), Given: opt(x.Reading.Given)})
	}
	return out
}

func opt(s string) gen.OptString {
	if s == "" {
		return gen.OptString{}
	}
	return gen.NewOptString(s)
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// lexicalBatch is the maxItems of lexical's toPinyin and romanize values (lexical v0.2.1 contract/openapi.yaml).
const lexicalBatch = 1000

type lexicalReader struct {
	ctx context.Context
	lx  *lexical.Gear
}

func (r lexicalReader) Pinyin(texts []string) ([][]ops.Syllable, error) {
	var out [][]ops.Syllable
	for chunk := range slices.Chunk(texts, lexicalBatch) {
		res, err := r.lx.ToPinyin(r.ctx, &lexicalgen.PinyinRequest{Values: chunk, Style: lexicalgen.NewOptPinyinRequestStyle(lexicalgen.PinyinRequestStyleMarks)})
		if err != nil {
			return nil, err
		}
		for _, x := range res.Results {
			syllables := make([]ops.Syllable, len(x.Syllables))
			for i, s := range x.Syllables {
				syllables[i] = ops.Syllable{Pinyin: s.Pinyin, Readings: s.Readings}
			}
			out = append(out, syllables)
		}
	}
	return out, nil
}

func (r lexicalReader) Romanize(texts []string) ([]string, error) {
	var out []string
	for chunk := range slices.Chunk(texts, lexicalBatch) {
		res, err := r.lx.Romanize(r.ctx, &lexicalgen.RomanizeRequest{Values: chunk})
		if err != nil {
			return nil, err
		}
		for _, x := range res.Results {
			out = append(out, x.Text)
		}
	}
	return out, nil
}

// addressBatch is the maxItems of address's parseAddresses values (address v0.1.0 contract/openapi.yaml).
const addressBatch = 1000

func (g *Gear) ParseCompanyNames(ctx context.Context, req *gen.CompanyRequest) (*gen.ParseCompanyNamesOK, error) {
	p, err := get(g.forms)
	if err != nil {
		return nil, err
	}
	date := req.Date.Or(g.now().UTC())
	forms := ops.FormPack{Pack: p}
	cs := make([]ops.Company, len(req.Values))
	for i, v := range req.Values {
		if cs[i], err = ops.ParseCompany(v, req.Country.Value, forms); err != nil {
			return nil, err
		}
	}
	regions := map[string][]ops.Division{}
	if texts := ops.CompanyRegionTexts(cs); len(texts) > 0 {
		a, err := g.address()
		if err != nil {
			return nil, err
		}
		for chunk := range slices.Chunk(texts, addressBatch) {
			res, err := a.ParseAddresses(ctx, &addressgen.ParseRequest{Country: addressgen.DivisionCountryCN, Date: addressgen.NewOptDate(date), Values: chunk})
			if err != nil {
				return nil, err
			}
			for i, r := range res.Results {
				if len(r.Divisions) == 0 || r.Detail.Value != "" || r.PostalCode.Set || len(r.Problems) > 0 {
					continue
				}
				ds := make([]ops.Division, len(r.Divisions))
				for j, d := range r.Divisions {
					ds[j] = ops.Division{Code: d.Code.Value, Name: d.Name, Level: d.Level}
				}
				regions[chunk[i]] = ds
			}
		}
	}
	ops.FinishCompanies(cs, regions)
	out := &gen.ParseCompanyNamesOK{LegalformsVersion: p.Meta.Version, Stale: g.stale(p), Results: make([]gen.CompanyName, len(cs))}
	for i, c := range cs {
		out.Results[i] = companyOf(c)
	}
	return out, nil
}

func companyOf(c ops.Company) gen.CompanyName {
	out := gen.CompanyName{
		BaseName: c.BaseName, Branch: opt(c.Branch), TradeName: opt(c.TradeName), Industry: opt(c.Industry), Group: opt(c.Group),
		Problems: make([]gen.CompanyProblem, len(c.Problems)),
	}
	for i, p := range c.Problems {
		out.Problems[i] = gen.CompanyProblem(p)
	}
	if f := c.Form; f != nil {
		lf := gen.LegalForm{Text: f.Text, Position: gen.LegalFormPositionSuffix, Forms: make([]gen.FormMatch, len(f.Forms))}
		if f.Prefix {
			lf.Position = gen.LegalFormPositionPrefix
		}
		for i, m := range f.Forms {
			lf.Forms[i] = gen.FormMatch{Category: gen.FormCategory(m.Category), Country: opt(m.Country), Abbreviation: m.Abbreviation, Name: opt(m.Name)}
		}
		out.LegalForm = gen.NewOptLegalForm(lf)
	}
	if r := c.Region; r != nil {
		reg := gen.CompanyNameRegion{Text: r.Text, Divisions: make([]gen.CompanyNameRegionDivisionsItem, len(r.Divisions))}
		for i, d := range r.Divisions {
			reg.Divisions[i] = gen.CompanyNameRegionDivisionsItem{Code: opt(d.Code), Name: d.Name, Level: d.Level}
		}
		out.Region = gen.NewOptCompanyNameRegion(reg)
	}
	return out
}

func (g *Gear) NewError(ctx context.Context, err error) *gen.ProblemStatusCode {
	p := gearkit.ProblemFor(ctx, err)
	return &gen.ProblemStatusCode{StatusCode: p.Status, Response: gen.Problem{
		Type: "about:blank", Status: p.Status, Code: p.Code, Retryable: p.Retryable,
		Detail: gen.NewOptString(p.Detail),
	}}
}
