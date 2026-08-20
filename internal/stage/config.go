package stage

// Config Stage 配置描述。
type Config struct {
	Name   string
	Kind   string
	Params map[string]string
}

// CloneConfig 拷贝配置。
func CloneConfig(c Config) Config {
	out := Config{Name: c.Name, Kind: c.Kind}
	if c.Params != nil {
		out.Params = make(map[string]string, len(c.Params))
		for k, v := range c.Params {
			out.Params[k] = v
		}
	}
	return out
}

// CloneConfigs 拷贝切片。
func CloneConfigs(in []Config) []Config {
	out := make([]Config, len(in))
	for i := range in {
		out[i] = CloneConfig(in[i])
	}
	return out
}
