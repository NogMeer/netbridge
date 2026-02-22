//go:build !android

package netbridge

import (
	"encoding/base64"
	"encoding/json"

	"github.com/nogmeer/netbridge/dns"
	"github.com/nogmeer/netbridge/nodep"
)

type ResolverRequest struct {
	Dns        string `json:"dns,omitempty"`
	DeviceName string `json:"deviceName,omitempty"`
}

// Create a new resolver request encoded as base64.
func NewResolverRequest(dnsAddr, deviceName string) (string, error) {
	request := ResolverRequest{
		Dns:        dnsAddr,
		DeviceName: deviceName,
	}

	requestBytes, err := json.Marshal(&request)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(requestBytes), nil
}

// Setup the name resolver with the given configuration.
func SetupResolver(base64Text string) string {
	var response nodep.CallResponse[string]
	req, err := base64.StdEncoding.DecodeString(base64Text)
	if err != nil {
		return response.EncodeToBase64("", err)
	}
	var request ResolverRequest
	err = json.Unmarshal(req, &request)
	if err != nil {
		return response.EncodeToBase64("", err)
	}
	dns.InitDns(request.Dns, request.DeviceName)
	return response.EncodeToBase64("", err)
}

// Clear the name resolver configuration.
func ClearResolver() string {
	var response nodep.CallResponse[string]
	dns.ResetDns()
	return response.EncodeToBase64("", nil)
}
