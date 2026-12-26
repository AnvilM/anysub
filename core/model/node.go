package model

// Protocol is the kind of a resulting outbound.
type Protocol string

const (
	ProtocolVLESS       Protocol = "vless"
	ProtocolShadowsocks Protocol = "shadowsocks"
	ProtocolURLTest     Protocol = "urltest"
)

// Target is what a build produces.
type Target string

const (
	TargetSingBox Target = "sing-box"
	TargetXray    Target = "xray"
	TargetLinks   Target = "links"
)

// Values of TLS.Security.
const (
	SecurityTLS     = "tls"
	SecurityReality = "reality"
)

// Values of Transport.Type.
const (
	TransportWS    = "ws"
	TransportXHTTP = "xhttp"
)

// Node is a proxy server or a urltest group. Exactly one of VLESS, Shadowsocks
// and Group is set, according to Protocol.
type Node struct {
	Tag      string
	Server   string // domain or IP without brackets
	Port     uint16
	Source   string
	Protocol Protocol

	TLS       *TLS       // nil = no TLS
	Transport *Transport // nil = TCP
	Detour    *Node      // outbound the node connects through

	// OriginServer is Server as parsed from the subscription.
	OriginServer string

	// Name is the tag as parsed and Occurrence the 1-based number of the node
	// among those of its source with this name. Both are empty for a group.
	Name       string
	Occurrence int

	VLESS       *VLESS
	Shadowsocks *Shadowsocks
	Group       *Group
}

// TLS holds the settings of ordinary TLS or reality.
type TLS struct {
	Security    string // SecurityTLS or SecurityReality
	SNI         string
	Fingerprint string   // lower case
	ALPN        []string // ordinary TLS only
	PublicKey   string   // reality only
	ShortID     string   // reality only
	SpiderX     string   // reality only
	Insecure    *bool    // nil unless the scenario sets it
	VerifyName  string   // name the certificate is verified by, if not SNI
}

// Transport holds the settings of the ws or xhttp transport.
type Transport struct {
	Type  string // TransportWS or TransportXHTTP
	Path  string
	Host  string
	Mode  string         // xhttp only
	Extra map[string]any // xhttp only; numbers are json.Number
}

// VLESS holds the settings specific to VLESS.
type VLESS struct {
	UUID string
	Flow string
}

// Shadowsocks holds the settings specific to Shadowsocks.
type Shadowsocks struct {
	Method     string
	Password   string
	Plugin     string
	PluginOpts string
}

// Group holds the settings of a urltest group.
type Group struct {
	Members []*Node
	Params  map[string]any // applied on top of the group template
}
