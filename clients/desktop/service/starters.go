package service

// starter is the initial content of a new scenario.
type starter struct {
	scenario     string
	templatePath string // empty = no template
	template     string
}

var starters = map[string]starter{
	"singbox-local": {
		scenario: `target: sing-box
templates:
  base: templates/singbox/local-proxy.json
steps:
  - urltest: { tag: auto }
`,
		templatePath: "templates/singbox/local-proxy.json",
		template: `{
  "inbounds": [
    { "type": "mixed", "tag": "local", "listen": "127.0.0.1", "listen_port": 2080 }
  ],
  "route": { "final": "auto" }
}
`,
	},
	"xray-local": {
		scenario: `target: xray
templates:
  base: templates/xray/local-proxy.json
steps:
  - urltest: { tag: auto }
`,
		templatePath: "templates/xray/local-proxy.json",
		template: `{
  "inbounds": [
    { "tag": "local", "protocol": "socks", "listen": "127.0.0.1", "port": 2080, "settings": { "udp": true } }
  ],
  "routing": {
    "rules": [ { "type": "field", "inboundTag": ["local"], "balancerTag": "auto" } ]
  }
}
`,
	},
	"links":         {scenario: "target: links\n"},
	"singbox-empty": {scenario: "target: sing-box\n"},
}
