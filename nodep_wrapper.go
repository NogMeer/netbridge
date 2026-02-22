package netbridge

import (
	"encoding/base64"

	"github.com/nogmeer/netbridge/nodep"
	"github.com/nogmeer/netbridge/share"
	"github.com/xtls/xray-core/infra/conf"
)

type openPortsResponse struct {
	Ports []int `json:"ports,omitempty"`
}

// Find available network ports.
// quantity specifies how many ports are needed.
func FindOpenPorts(quantity int) string {
	var response nodep.CallResponse[*openPortsResponse]
	ports, err := nodep.GetFreePorts(quantity)
	if err != nil {
		return response.EncodeToBase64(nil, err)
	}
	var res openPortsResponse
	res.Ports = ports
	return response.EncodeToBase64(&res, nil)
}

// Parse share links into stream relay configuration.
// Supports various formats including plain text, base64, and YAML.
func ParseLinksToConfig(base64Text string) string {
	var response nodep.CallResponse[*conf.Config]
	links, err := base64.StdEncoding.DecodeString(base64Text)
	if err != nil {
		return response.EncodeToBase64(nil, err)
	}
	config, err := share.ConvertShareLinksToXrayJson(string(links))
	return response.EncodeToBase64(config, err)
}

// Export stream relay configuration as share links.
func ExportConfigToLinks(base64Text string) string {
	var response nodep.CallResponse[string]
	data, err := base64.StdEncoding.DecodeString(base64Text)
	if err != nil {
		return response.EncodeToBase64("", err)
	}
	links, err := share.ConvertXrayJsonToShareLinks(data)
	return response.EncodeToBase64(links, err)
}
