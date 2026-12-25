package httpapi

import (
	"gopkg.in/yaml.v3"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type installRequest struct {
	icon                                      string
	PrimaryService                            string                   `json:"primaryService,omitempty"`
	ServiceLimits                             map[string]installLimits `json:"serviceLimits,omitempty"`
	OptionsRevision                           string                   `json:"optionsRevision,omitempty"`
	InitialUsername                           string                   `json:"initialUsername,omitempty"`
	InitialPassword                           string                   `json:"initialPassword,omitempty"`
	AdminPassword                             string                   `json:"adminPassword,omitempty"`
	MediaFolder                               string                   `json:"mediaFolder,omitempty"`
	AdminName                                 string                   `json:"adminName,omitempty"`
	AdminEmail                                string                   `json:"adminEmail,omitempty"`
	MigrationFile                             string                   `json:"migrationFile,omitempty"`
	MigrationURL                              string                   `json:"migrationURL,omitempty"`
	MigrationPassphrase                       string                   `json:"migrationPassphrase,omitempty"`
	AccessMode                                string                   `json:"accessMode,omitempty"`
	Domain                                    string                   `json:"domain,omitempty"`
	GithubToken                               string                   `json:"githubToken,omitempty"`
	StoragePath                               string                   `json:"storagePath,omitempty"`
	Limits                                    *installLimits
	Environment                               map[string]string
	primary                                   string
	udp                                       []int
	services                                  obj
	configs                                   obj
	bindings                                  []int
	details                                   []string
	AppID, PlanID, Name, Image, Data, Compose string
	Port, ContainerPort                       int
}
type service struct {
	Image       string
	Ports       []string
	Volumes     []string
	Environment map[string]string
	Command     []string
	Entrypoint  []string
	Depends     []string `yaml:"depends_on"`
}

var customID = regexp.MustCompile("^[a-z][a-z0-9-]{1,39}$")

var variableName = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]{0,127}$")

func customOptions(row obj, s service) (string, bool) {
	if len(s.Environment) > 128 {
		return "", false
	}
	env := map[string]string{}
	keys := []string{}
	for k, v := range s.Environment {
		if !variableName.MatchString(k) || len(v) > 8192 || strings.ContainsRune(v, 0) {
			return "", false
		}
		env[k] = strings.ReplaceAll(v, "$", "$$")
		keys = append(keys, k)
	}
	for k, items := range map[string][]string{"command": s.Command, "entrypoint": s.Entrypoint} {
		if len(items) > 128 {
			return "", false
		}
		if len(items) == 0 {
			continue
		}
		args := []string{}
		for _, v := range items {
			if strings.ContainsRune(v, 0) || len(v) > 8192 {
				return "", false
			}
			args = append(args, strings.ReplaceAll(v, "$", "$$"))
		}
		row[k] = args
	}
	if len(env) == 0 {
		return "", true
	}
	sort.Strings(keys)
	row["environment"] = env
	return " · Variabel: " + strings.Join(keys, ", "), true
}
func (in *installRequest) custom() (recipe, bool) {
	if !customID.MatchString(in.Name) {
		return recipe{}, false
	}
	if in.Compose == "" {
		if in.PrimaryService != "" && in.PrimaryService != "app" || len(in.ServiceLimits) > 0 {
			return recipe{}, false
		}
		in.primary = "app"
		if len(in.Environment) > 0 {
			row := obj{"image": in.Image, "restart": "no", "ports": []string{"127.0.0.1:" + strconv.Itoa(in.Port) + ":" + strconv.Itoa(in.ContainerPort)}, "volumes": bindData("./data", in.Data), "security_opt": []string{"no-new-privileges=true"}}
			label, ok := customOptions(row, service{Environment: in.Environment})
			if !ok {
				return recipe{}, false
			}
			in.services = obj{"app": row}
			in.details = []string{in.Image + " · ./data → " + in.Data + label}
		}
		return recipe{Image: in.Image, Port: in.ContainerPort, Data: in.Data}, pinned.MatchString(in.Image) && dataPath.MatchString(in.Data) && in.ContainerPort > 0 && in.ContainerPort <= 65535
	}
	var y struct{ Services map[string]service }
	d := yaml.NewDecoder(strings.NewReader(in.Compose))
	d.KnownFields(true)
	if d.Decode(&y) != nil || len(y.Services) < 1 || len(y.Services) > 8 || d.Decode(&struct{}{}) != io.EOF {
		return recipe{}, false
	}
	in.services = obj{}
	in.bindings = nil
	in.details = nil
	names := []string{}
	for name := range y.Services {
		names = append(names, name)
	}
	sort.Strings(names)
	seen := map[string]bool{}
	sources := map[string]bool{}
	in.udp = nil
	in.primary = ""
	var primary recipe
	for _, name := range names {
		s := y.Services[name]
		if !customID.MatchString(name) || !pinned.MatchString(s.Image) || len(s.Ports) > 16 || len(s.Volumes) < 1 || len(s.Volumes) > 16 {
			return recipe{}, false
		}
		for _, dep := range s.Depends {
			if _, ok := y.Services[dep]; !ok || dep == name {
				return recipe{}, false
			}
		}
		prefix := "./data"
		if len(names) > 1 || len(s.Volumes) > 1 {
			prefix += "/" + name
		}
		mounts := []obj{}
		targets := map[string]bool{}
		for i, item := range s.Volumes {
			parts := strings.Split(item, ":")
			src := prefix
			if i > 0 {
				src += "-" + strconv.Itoa(i)
			}
			if len(parts) != 2 || parts[0] != src || !dataPath.MatchString(parts[1]) || targets[parts[1]] || sources[src] {
				return recipe{}, false
			}
			sources[src] = true
			targets[parts[1]] = true
			mounts = append(mounts, bindData(src, parts[1])...)
		}
		def := obj{"image": s.Image, "restart": "no", "volumes": mounts, "security_opt": []string{"no-new-privileges=true"}}
		suffix, ok := customOptions(def, s)
		if !ok {
			return recipe{}, false
		}
		if len(s.Depends) > 0 {
			def["depends_on"] = s.Depends
		}
		label := name + " · " + s.Image + " · " + strings.Join(s.Volumes, ", ") + suffix
		bindings := []string{}
		for _, raw := range s.Ports {
			mapping, proto, has := strings.Cut(raw, "/")
			if !has {
				proto = "tcp"
			}
			if proto != "tcp" && proto != "udp" {
				return recipe{}, false
			}
			ports := strings.Split(strings.TrimPrefix(mapping, "127.0.0.1:"), ":")
			if len(ports) != 2 {
				return recipe{}, false
			}
			ext, e := strconv.Atoi(ports[0])
			inner, f := strconv.Atoi(ports[1])
			key := strconv.Itoa(ext) + "/" + proto
			if e != nil || f != nil || ext < 1024 || ext > 65535 || inner < 1 || inner > 65535 || seen[key] {
				return recipe{}, false
			}
			seen[key] = true
			if in.primary == "" && (in.PrimaryService == "" || in.PrimaryService == name) {
				in.primary = name
				in.Port = ext
				primary = recipe{Image: s.Image, Port: inner, Data: mounts[0]["target"].(string)}
			}
			binding := "127.0.0.1:" + strconv.Itoa(ext) + ":" + strconv.Itoa(inner) + "/" + proto
			bindings = append(bindings, binding)
			label += " · " + binding
			if proto == "udp" {
				in.udp = append(in.udp, ext)
			} else {
				in.bindings = append(in.bindings, ext)
			}
		}
		if len(bindings) > 0 {
			def["ports"] = bindings
		}
		in.services[name] = def
		in.details = append(in.details, label)
	}
	_, ok := order(in.services)
	if !ok || in.primary == "" {
		return recipe{}, false
	}
	for name, v := range in.ServiceLimits {
		if name == in.primary || in.services[name] == nil {
			return recipe{}, false
		}
		applyServiceLimit(in.services[name].(obj), v)
	}
	for i, name := range names {
		if name == in.primary {
			in.details[i] = "Utama · " + in.details[i]
		}
		if v, found := in.ServiceLimits[name]; found {
			in.details[i] += " · " + strconv.FormatFloat(v.CPU, 'f', -1, 64) + " vCPU · " + strconv.Itoa(v.RAM) + " MiB"
		}
	}
	return primary, true
}

func (in *installRequest) validLimits(c obj) bool {
	totalCPU := 0.0
	var totalRAM uint64
	add := func(v installLimits) bool {
		if !v.valid(c) {
			return false
		}
		totalCPU += v.CPU
		totalRAM += uint64(v.RAM)
		return totalCPU <= c["allocatableCpu"].(float64) && totalRAM <= c["allocatableRamMiB"].(uint64)
	}
	if in.Limits != nil && !add(*in.Limits) {
		return false
	}
	for _, v := range in.ServiceLimits {
		if !add(v) {
			return false
		}
	}
	return true
}
