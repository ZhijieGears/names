package data

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/names/ops"
)

// tradenameCommit pins the commit of https://github.com/RealAoss/tradename (v0.1.3, MIT License) whose table of
// legal forms (src/tradename/legal.py, _DATA) is read.
const tradenameCommit = "63daf51ac683c7336af41c89640ca2f3ee523e37"

// LegalFormColumns: a row per way of writing legal forms, folded (key, ops.Fold: S.L., SL and s. l. are one key),
// and the forms written so (forms, read by ops.FormPack: a JSON array of [category, country (ISO 3166-1 alpha-2,
// empty for a form used in many countries), abbreviation, name in the local language (may be empty)]). The
// categories are those of data/legalforms/sources/tradename-legal.txt (CATEGORIES).
var LegalFormColumns = []string{"key", "forms"}

// Categories of data/legalforms/sources/tradename-legal.txt (CATEGORIES), which ownForms also use.
const (
	limitedLiability            = "limited_liability"
	jointStock                  = "joint_stock"
	publicJointStock            = "public_joint_stock"
	generalPartnership          = "general_partnership"
	limitedPartnership          = "limited_partnership"
	limitedLiabilityPartnership = "limited_liability_partnership"
	singleOwner                 = "single_owner"
	cooperative                 = "cooperative"
)

// ownForm is a legal form compiled from a country's company law: the ways the law (or the abbreviations in use,
// where the law gives none) writes it in a name (contract/openapi.yaml, parseCompanyNames).
type ownForm struct {
	country, category, abbreviation, name string
	texts                                 []string
}

// ownForms are the forms data/legalforms/sources/tradename-legal.txt lacks, each from the law of its country.
var ownForms = []ownForm{
	// CN: 中华人民共和国公司法 (2023) article 7; 中华人民共和国合伙企业法 (2006) articles 15, 56 and 62.
	{"CN", limitedLiability, "有限公司", "有限责任公司", []string{"有限责任公司", "有限公司"}},
	{"CN", jointStock, "股份公司", "股份有限公司", []string{"股份有限公司", "股份公司"}},
	{"CN", generalPartnership, "普通合伙", "普通合伙企业", []string{"普通合伙"}},
	{"CN", limitedLiabilityPartnership, "特殊普通合伙", "特殊的普通合伙企业", []string{"特殊普通合伙"}},
	{"CN", limitedPartnership, "有限合伙", "有限合伙企业", []string{"有限合伙"}},
	// ES: Ley de Sociedades de Capital (Real Decreto Legislativo 1/2010) articles 6 and 13
	// (https://www.boe.es/buscar/act.php?id=BOE-A-2010-10544).
	{"ES", limitedLiability, "SL", "Sociedad de Responsabilidad Limitada", []string{"Sociedad de Responsabilidad Limitada", "Sociedad Limitada", "S.R.L.", "S.L."}},
	{"ES", singleOwner, "SLU", "Sociedad Limitada Unipersonal", []string{"S.L.U.", "Sociedad Limitada Unipersonal"}},
	{"ES", jointStock, "SA", "Sociedad Anónima", []string{"Sociedad Anónima", "S.A."}},
	{"ES", singleOwner, "SAU", "Sociedad Anónima Unipersonal", []string{"S.A.U.", "Sociedad Anónima Unipersonal"}},
	// ES: Ley 44/2015 de Sociedades Laborales y Participadas article 1.3
	// (https://www.boe.es/buscar/act.php?id=BOE-A-2015-12773).
	{"ES", limitedLiability, "SLL", "Sociedad Limitada Laboral", []string{"Sociedad Limitada Laboral", "S.L.L.", "S.R.L.L."}},
	{"ES", jointStock, "SAL", "Sociedad Anónima Laboral", []string{"Sociedad Anónima Laboral", "S.A.L."}},
	// ES: Ley 27/1999 de Cooperativas article 1.4 (https://www.boe.es/buscar/act.php?id=BOE-A-1999-15681).
	{"ES", cooperative, "S. Coop.", "Sociedad Cooperativa", []string{"Sociedad Cooperativa", "S. Coop."}},
	// ES: Código de Comercio (1885) articles 126 and 146 (https://www.boe.es/buscar/act.php?id=BOE-A-1885-6627).
	{"ES", generalPartnership, "SRC", "Sociedad Regular Colectiva", []string{"Sociedad Colectiva", "Sociedad Regular Colectiva", "S.R.C.", "S.C."}},
	{"ES", limitedPartnership, "S. en C.", "Sociedad Comanditaria", []string{"Sociedad Comanditaria", "S. en C.", "S. Com."}},
	// JP: 会社法 (平成17年法律第86号) article 6(2) (https://laws.e-gov.go.jp/law/417AC0000000086); 有限会社: 会社法の施行に伴う
	// 関係法律の整備等に関する法律 article 3(1) (https://laws.e-gov.go.jp/law/417AC0000000087). The bracketed
	// abbreviations are Unicode's parenthesized ideographs (Enclosed CJK Letters and Months: ㈱ U+3231, ㈲ U+3232,
	// ㈾ U+323E, ㈴ U+3234).
	{"JP", jointStock, "株式会社", "株式会社", []string{"株式会社", "(株)", "Kabushiki Kaisha", "Kabushiki Gaisha", "K.K."}},
	{"JP", generalPartnership, "合名会社", "合名会社", []string{"合名会社", "(名)", "Gomei Kaisha"}},
	{"JP", limitedPartnership, "合資会社", "合資会社", []string{"合資会社", "(資)", "Goshi Kaisha"}},
	{"JP", limitedLiability, "合同会社", "合同会社", []string{"合同会社", "(同)", "Godo Kaisha", "Godo Gaisha", "G.K."}},
	{"JP", limitedLiability, "有限会社", "有限会社", []string{"有限会社", "(有)", "Yugen Kaisha", "Y.K."}},
	// KR: 상법 article 19 (https://www.law.go.kr/법령/상법); ㈜ is Unicode's PARENTHESIZED HANGUL CIEUC U (U+321C).
	{"KR", jointStock, "주식회사", "주식회사", []string{"주식회사", "(주)"}},
	{"KR", limitedLiability, "유한회사", "유한회사", []string{"유한회사", "(유)"}},
	{"KR", limitedLiability, "유한책임회사", "유한책임회사", []string{"유한책임회사"}},
	{"KR", generalPartnership, "합명회사", "합명회사", []string{"합명회사"}},
	{"KR", limitedPartnership, "합자회사", "합자회사", []string{"합자회사"}},
	// PT: Código das Sociedades Comerciais articles 200, 270-B and 275
	// (https://diariodarepublica.pt/dr/legislacao-consolidada/decreto-lei/1986-34443975).
	{"PT", limitedLiability, "Lda.", "Sociedade por Quotas", []string{"Limitada", "Lda."}},
	{"PT", singleOwner, "Unipessoal Lda.", "Sociedade Unipessoal por Quotas", []string{"Unipessoal, Lda.", "Unipessoal Lda.", "Sociedade Unipessoal Lda."}},
	{"PT", jointStock, "S.A.", "Sociedade Anónima", []string{"Sociedade Anónima", "S.A."}},
	// BR: Código Civil (Lei 10.406/2002) article 1.158 (https://www.planalto.gov.br/ccivil_03/leis/2002/l10406compilada.htm);
	// Lei 6.404/1976 article 3 (https://www.planalto.gov.br/ccivil_03/leis/l6404consol.htm).
	{"BR", limitedLiability, "Ltda.", "Sociedade Limitada", []string{"Limitada", "Ltda."}},
	{"BR", jointStock, "S.A.", "Sociedade Anônima", []string{"Sociedade Anônima", "S.A.", "Companhia", "Cia."}},
	// MX: Ley General de Sociedades Mercantiles articles 59, 88, 215 and 260 (https://www.diputados.gob.mx/LeyesBiblio/pdf/LGSM.pdf).
	{"MX", limitedLiability, "S. de R.L.", "Sociedad de Responsabilidad Limitada", []string{"Sociedad de Responsabilidad Limitada", "S. de R.L.", "S. de R.L. de C.V."}},
	{"MX", jointStock, "S.A.", "Sociedad Anónima", []string{"Sociedad Anónima", "S.A.", "S.A. de C.V.", "Sociedad Anónima de Capital Variable"}},
	{"MX", jointStock, "S.A.S.", "Sociedad por Acciones Simplificada", []string{"Sociedad por Acciones Simplificada", "S.A.S.", "S.A.S. de C.V."}},
	// AR: Ley General de Sociedades 19.550 articles 147 and 164
	// (https://servicios.infoleg.gob.ar/infolegInternet/anexos/25000-29999/25553/texact.htm); Ley 27.349 article 36
	// (https://servicios.infoleg.gob.ar/infolegInternet/anexos/270000-274999/273567/texact.htm).
	{"AR", limitedLiability, "S.R.L.", "Sociedad de Responsabilidad Limitada", []string{"Sociedad de Responsabilidad Limitada", "S.R.L."}},
	{"AR", jointStock, "S.A.", "Sociedad Anónima", []string{"Sociedad Anónima", "S.A."}},
	{"AR", jointStock, "S.A.S.", "Sociedad por Acciones Simplificada", []string{"Sociedad por Acciones Simplificada", "S.A.S."}},
	// CL: Ley 18.046 de Sociedades Anónimas article 8 (https://www.bcn.cl/leychile/navegar?idNorma=29473); Código
	// de Comercio article 425 (https://www.bcn.cl/leychile/navegar?idNorma=1974).
	{"CL", jointStock, "S.A.", "Sociedad Anónima", []string{"Sociedad Anónima", "S.A."}},
	{"CL", jointStock, "SpA", "Sociedad por Acciones", []string{"Sociedad por Acciones", "SpA"}},
	// CO: Ley 1258 de 2008 article 5 (https://cancilleria.gov.co/sites/default/files/Normograma/docs/ley_1258_2008.htm); Código
	// de Comercio article 373 (https://www.secretariasenado.gov.co/senado/basedoc/codigo_comercio.html).
	{"CO", jointStock, "S.A.S.", "Sociedad por Acciones Simplificada", []string{"Sociedad por Acciones Simplificada", "S.A.S."}},
	{"CO", jointStock, "S.A.", "Sociedad Anónima", []string{"Sociedad Anónima", "S.A."}},
	// PE: Ley General de Sociedades 26887 articles 50, 235, 250 and 283
	// (https://www.leyes.congreso.gob.pe/Documentos/Leyes/26887.pdf).
	{"PE", jointStock, "S.A.", "Sociedad Anónima", []string{"Sociedad Anónima", "S.A."}},
	{"PE", jointStock, "S.A.C.", "Sociedad Anónima Cerrada", []string{"Sociedad Anónima Cerrada", "S.A.C."}},
	{"PE", publicJointStock, "S.A.A.", "Sociedad Anónima Abierta", []string{"Sociedad Anónima Abierta", "S.A.A."}},
	{"PE", limitedLiability, "S.R.L.", "Sociedad Comercial de Responsabilidad Limitada", []string{"Sociedad Comercial de Responsabilidad Limitada", "S.R.L."}},
}

// legalForms reads the table of tradename (data/legalforms/sources/tradename-legal.txt: one form per line between
// `_DATA = """` and `"""`, "category | CANONICAL | countries | spelling ; spelling ...", countries ISO 3166-1
// alpha-2 or * for generic, a spelling starting with ! is one tradename trusts only at the end of a name, which is
// the only place this Gear reads a form at) and adds ownForms. The forms carry no dates (tradename gives none, the
// laws are those in force), so the package is a snapshot.
var legalForms = build.Recipe{
	License: "MIT",
	Attribution: "Legal forms of tradename (https://github.com/RealAoss/tradename), MIT License, Copyright (c) 2026 tradename contributors; " +
		"with forms from the company laws of CN, ES, JP, KR, PT, BR, MX, AR, CL, CO and PE",
	Snapshot: true,
	Sources: func(time.Time) map[string]string {
		return map[string]string{"tradename-legal.txt": "https://raw.githubusercontent.com/RealAoss/tradename/" + tradenameCommit + "/src/tradename/legal.py"}
	},
	Build: func(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
		meta := datapack.Meta{Columns: LegalFormColumns, Keys: map[string][]string{"key": {"key"}}}
		b, err := sources.ReadFile("tradename-legal.txt")
		if err != nil {
			return meta, nil, err
		}
		_, table, ok := strings.Cut(string(b), "_DATA = \"\"\"")
		table, _, ok2 := strings.Cut(table, "\"\"\"")
		if !ok || !ok2 {
			return meta, nil, fmt.Errorf("tradename-legal.txt: no _DATA table")
		}
		byKey := map[string][][4]string{}
		add := func(text string, form [4]string) {
			k := ops.Fold(text)
			if k == "" || slices.Contains(byKey[k], form) {
				return
			}
			byKey[k] = append(byKey[k], form)
		}
		lines := 0
		for _, line := range strings.Split(table, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			f := strings.Split(line, "|")
			if len(f) != 4 {
				return meta, nil, fmt.Errorf("tradename-legal.txt: %q has %d fields", line, len(f))
			}
			lines++
			category, abbr := strings.TrimSpace(f[0]), strings.TrimSpace(f[1])
			for _, cc := range strings.Split(f[2], ",") {
				cc = strings.TrimSpace(cc)
				if cc == "*" {
					cc = ""
				}
				for _, sp := range strings.Split(f[3], ";") {
					add(strings.TrimPrefix(strings.TrimSpace(sp), "!"), [4]string{category, cc, abbr, ""})
				}
			}
		}
		if lines < 80 {
			return meta, nil, fmt.Errorf("tradename-legal.txt: only %d forms read", lines)
		}
		// A form compiled from a country's law takes the place of tradename's forms of that country under the same
		// spelling (tradename reads S.L.U. as its SL, the Ley de Sociedades de Capital article 13 as unipersonal).
		for _, f := range ownForms {
			for _, t := range f.texts {
				k := ops.Fold(t)
				byKey[k] = slices.DeleteFunc(byKey[k], func(x [4]string) bool { return x[1] == f.country && x[3] == "" })
			}
		}
		for _, f := range ownForms {
			for _, t := range f.texts {
				add(t, [4]string{f.category, f.country, f.abbreviation, f.name})
			}
		}
		var rows []datapack.Row
		for _, k := range slices.Sorted(maps.Keys(byKey)) {
			forms, err := json.Marshal(byKey[k])
			if err != nil {
				return meta, nil, err
			}
			rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{"key": k, "forms": string(forms)}})
		}
		return meta, rows, nil
	},
}
