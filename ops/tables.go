package ops

import (
	"encoding/json"
	"fmt"

	"github.com/ZhijieGears/gearkit/go/datapack"
)

// SurnamePack reads the surnames data package (data/surnames.go: columns surname, reading, plain) (contract/openapi.yaml).
type SurnamePack struct{ Pack *datapack.Pack }

func (s SurnamePack) Surname(text string) (Surname, bool) {
	var buf [2]int
	rows := s.Pack.Find("surname", text, buf[:0])
	if len(rows) == 0 {
		return Surname{}, false
	}
	return Surname{Reading: s.Pack.Value(rows[0], "reading"), Plain: s.Pack.Value(rows[0], "plain")}, true
}

// FormPack reads the legalforms data package (contract/openapi.yaml, FormMatch; columns key and forms, a JSON array of
// [category, country, abbreviation, name]).
type FormPack struct{ Pack *datapack.Pack }

func (f FormPack) Find(key string) ([]FormRow, error) {
	if key == "" {
		return nil, nil
	}
	var buf [1]int
	rows := f.Pack.Find("key", key, buf[:0])
	if len(rows) == 0 {
		return nil, nil
	}
	var forms [][4]string
	if err := json.Unmarshal([]byte(f.Pack.Value(rows[0], "forms")), &forms); err != nil {
		return nil, fmt.Errorf("legalforms %s: %w", key, err)
	}
	out := make([]FormRow, len(forms))
	for i, x := range forms {
		out[i] = FormRow{Category: x[0], Country: x[1], Abbreviation: x[2], Name: x[3]}
	}
	return out, nil
}
