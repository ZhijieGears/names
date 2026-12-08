package owngear

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/ZhijieGears/address"
	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/identifier/v3"
	"github.com/ZhijieGears/lexical"

	"github.com/ZhijieGears/names"
	"github.com/ZhijieGears/names/gen"
)

// Installed installs the released data packages as setup does, each Gear of the needs chain in its own directory
// (launchpad docs/platform/gears.md section 3.3): names, lexical, address and identifier; needs gives their
// directories for gearkit.Config.Needs.
func Installed() (dir string, needs map[string]gearkit.Needed, err error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", nil, err
	}
	root := filepath.Join(cache, "gears", "load")
	dir = filepath.Join(root, "names")
	needs = map[string]gearkit.Needed{}
	manifests := map[string][]byte{"lexical": lexical.Manifest, "address": address.Manifest, "identifier": identifier.Manifest}
	for name := range manifests {
		needs[name] = gearkit.Needed{Data: filepath.Join(root, "names-needs", name)}
	}
	manifests["names"] = names.Manifest
	for name, m := range manifests {
		d := dir
		if name != "names" {
			d = needs[name].Data
		}
		if err := os.MkdirAll(d, 0o755); err != nil {
			return "", nil, err
		}
		if err := datapack.Install(d, m); err != nil {
			return "", nil, err
		}
	}
	return dir, needs, nil
}

var Gear = sync.OnceValue(func() *names.Gear {
	dir, needs, err := Installed()
	if err != nil {
		panic(err)
	}
	c := gearkit.LoadModes()["lazy"]
	c.Needs = needs
	g, _, err := names.New(dir, c)
	if err != nil {
		panic(err)
	}
	return g
})

func request[T any](k map[string]any) *T {
	m := map[string]any{"values": []any{k["value"]}}
	if p, ok := k["params"].(map[string]any); ok {
		for key, v := range p {
			m[key] = v
		}
	}
	b, err := json.Marshal(m)
	if err != nil {
		panic(err)
	}
	var req T
	if err := json.Unmarshal(b, &req); err != nil {
		panic(err)
	}
	return &req
}

func PreparePersons(k map[string]any) any { return request[gen.PersonRequest](k) }

func RunPersons(in any) any {
	req, _ := in.(*gen.PersonRequest)
	out, err := Gear().ParsePersonNames(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return &out.Results[0]
}

func PrepareCompanies(k map[string]any) any { return request[gen.CompanyRequest](k) }

func RunCompanies(in any) any {
	req, _ := in.(*gen.CompanyRequest)
	out, err := Gear().ParseCompanyNames(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return &out.Results[0]
}
