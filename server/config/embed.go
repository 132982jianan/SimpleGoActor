package configdata

import "embed"

// EmbeddedConfigFS 内嵌默认拆分 YAML 配置文件，作为远程 etcd 与外部挂载目录缺失时的最终兜底数据源
//
//go:embed *.yml
var EmbeddedConfigFS embed.FS

// EmbeddedJSONFS 内嵌 Luban 导出的服务端 JSON 配置表，作为外部 config/json 目录未挂载时的默认回退数据源
//
//go:embed json/*.json
var EmbeddedJSONFS embed.FS
