package config

type ModuleConfig struct {
	A string `mapstructure:"a" json:"a"`
	B int    `mapstructure:"b" json:"b"`
}

func (c *ModuleConfig) SetEnvBindings() map[string]string {
	return map[string]string{
		"module.modulea.a": "MODULE_MODULE_A_A",
		"module.modulea.b": "MODULE_MODULE_A_B",
	}
}

func (c *ModuleConfig) SetDefaults() map[string]any {
	return map[string]any{
		"module.modulea.a": "",
		"module.modulea.b": 1,
	}
}
