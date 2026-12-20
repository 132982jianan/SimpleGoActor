package configdata

import "embed"

// EmbeddedJSONFS 内嵌 Luban 导出的服务端 JSON 配置表，作为外部 config/json 目录未挂载时的默认回退数据源
//
//go:embed json/*.json
var EmbeddedJSONFS embed.FS
