package config

/*
日志输出级别与格式配置
*/
type LogConfig struct {
	Level  string `yaml:"level"`  //日志输出级别（debug/info/warn/error）
	Format string `yaml:"format"` //日志输出格式（text/json）
}
