package model

// Node is another server running this same panel, reached over its token API
// at <scheme>://<address>:<port><basePath>apiv2. The panel creates and edits
// that server's inbounds through it the way its own page would; nothing about
// a node is part of this server's config.
type Node struct {
	Id     uint   `json:"id" form:"id" gorm:"primaryKey;autoIncrement"`
	Enable bool   `json:"enable" form:"enable"`
	Name   string `json:"name" form:"name"`
	Remark string `json:"remark" form:"remark"`
	// Region is the short country or region code shown on the node's card.
	Region   string `json:"region" form:"region"`
	Scheme   string `json:"scheme" form:"scheme"`
	Address  string `json:"address" form:"address"`
	Port     int    `json:"port" form:"port"`
	BasePath string `json:"basePath" form:"basePath"`
	Token    string `json:"token" form:"token"`
	// TLSVerification is verify (the system's CA), pin (the certificate must
	// match TLSPin), skip (no check) or mtls (a client certificate, together
	// with the system's CA).
	TLSVerification string `json:"tlsVerification" form:"tlsVerification"`
	TLSPin          string `json:"tlsPin" form:"tlsPin"`
	TLSCert         string `json:"tlsCert" form:"tlsCert"`
	TLSKey          string `json:"tlsKey" form:"tlsKey"`
	// AllowPrivate lets the node sit on a loopback, private or other non-public
	// address. Without it the panel only dials public addresses, so a node URL
	// cannot be pointed at something on this host or the local network.
	AllowPrivate bool   `json:"allowPrivate" form:"allowPrivate"`
	Desc         string `json:"desc" form:"desc"`
}
