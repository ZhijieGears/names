package compare

import (
	"fmt"
	"slices"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/names/bench/adapt/owngear"
	"github.com/ZhijieGears/names/bench/cases"
	"github.com/ZhijieGears/names/internal/casejson"
)

const Own = "自己写"

type Candidate struct {
	Name      string
	Footprint string
	Prepare   func(c map[string]any) any
	Run       func(in any) any
}

func (c Candidate) Input(k map[string]any) any {
	if c.Prepare == nil {
		return k
	}
	return c.Prepare(k)
}

type Part struct {
	Name       string
	Input      []string
	Candidates []Candidate
	Check      func(got any, k map[string]any) bool
}

var Parts = []Part{
	{Name: "人名拆分", Input: []string{"value"}, Candidates: []Candidate{own(owngear.PreparePersons, owngear.RunPersons)}},
	{Name: "人名读音", Input: []string{"value"}, Candidates: []Candidate{own(owngear.PreparePersons, owngear.RunPersons)}},
	{Name: "组织形式", Input: []string{"value"}, Candidates: []Candidate{own(owngear.PrepareCompanies, owngear.RunCompanies)}},
	{Name: "中文企业名称拆分", Input: []string{"value"}, Candidates: []Candidate{own(owngear.PrepareCompanies, owngear.RunCompanies)}},
}

// own is the Gear's implementation: the only candidate of each part that passes every case, so it is not timed
// (launchpad docs/platform/gears.md section 2.3, at least two fitting candidates) and has no footprint program.
func own(prepare func(map[string]any) any, run func(any) any) Candidate {
	return Candidate{Name: Own, Prepare: prepare, Run: run}
}

func Find(names []string) ([]Part, error) {
	if len(names) == 0 {
		return Parts, nil
	}
	var out []Part
	for _, n := range names {
		i := slices.IndexFunc(Parts, func(p Part) bool { return p.Name == n })
		if i < 0 {
			return nil, fmt.Errorf("no part named %q", n)
		}
		out = append(out, Parts[i])
	}
	return out, nil
}

func (p Part) Cases(root string) ([]map[string]any, []string, error) {
	src, err := cases.Of(p.Name)
	if err != nil {
		return nil, nil, err
	}
	return src.Read(p.Name, root)
}

func (p Part) BenchCandidates(cs []map[string]any) []bench.Candidate {
	var out []bench.Candidate
	for i, c := range p.Candidates {
		if c.Footprint == "" {
			continue
		}
		b := bench.Candidate{Index: i, Calls: make([]func(), len(cs))}
		for j, k := range cs {
			in := c.Input(k)
			b.Calls[j] = func() { c.Run(in) }
		}
		out = append(out, b)
	}
	return out
}

func (p Part) Passes(c Candidate, in any, k map[string]any, echo []string) (pass bool) {
	defer func() {
		if recover() != nil {
			pass = false
		}
	}()
	if p.Check != nil {
		return p.Check(c.Run(in), k)
	}
	return casejson.Matches(c.Run(in), k, p.Input, echo)
}
