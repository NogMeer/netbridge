package netbridge

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// writeConfigToFile writes the configuration to a file
func writeConfigToFile(config map[string]interface{}, path string) error {
	dir := filepath.Dir(path)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		err := os.MkdirAll(dir, os.ModePerm)
		if err != nil {
			return err
		}
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	return encoder.Encode(config)
}

func decodeVmessConfig(vmess string) (map[string]interface{}, error) {
	decodedVmess, err := base64.StdEncoding.DecodeString(vmess)
	if err != nil {
		return nil, err
	}

	var vmessConfig map[string]interface{}
	err = json.Unmarshal(decodedVmess, &vmessConfig)
	if err != nil {
		return nil, err
	}

	return vmessConfig, nil
}

func createTestConfig(vmessConfig map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"log": map[string]interface{}{
			"loglevel": "debug",
		},
		"inbounds": []map[string]interface{}{
			{
				"port":     1080,
				"protocol": "socks",
				"settings": map[string]interface{}{
					"auth": "noauth",
				},
			},
		},
		"outbounds": []map[string]interface{}{
			{
				"protocol": "vmess",
				"settings": map[string]interface{}{
					"vnext": []map[string]interface{}{
						{
							"address": vmessConfig["add"],
							"port":    vmessConfig["port"],
							"users": []map[string]interface{}{
								{
									"id":       vmessConfig["id"],
									"alterId":  vmessConfig["aid"],
									"security": vmessConfig["scy"],
								},
							},
						},
					},
				},
			},
		},
	}
}

func base64EncodeRequest(request interface{}) (string, error) {
	requestBytes, err := json.Marshal(request)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(requestBytes), nil
}

func handleTestResponse(response string, t *testing.T) {
	decoded, err := base64.StdEncoding.DecodeString(response)
	if err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(decoded, &result); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if success, ok := result["success"].(bool); !ok || !success {
		t.Fatalf("Validation failed: %v", response)
	}

	t.Log("Test passed successfully", string(decoded))
}

func TestValidateConfigWithVmess(t *testing.T) {
	vmess := `xxx`

	vmessConfig, err := decodeVmessConfig(vmess)
	if err != nil {
		t.Fatalf("Failed to decode VMess: %v", err)
	}

	relayConfig := createTestConfig(vmessConfig)

	projectRoot, _ := filepath.Abs(".")
	configPath := filepath.Join(projectRoot, "config", "relay_config_test.json")

	err = writeConfigToFile(relayConfig, configPath)
	if err != nil {
		t.Fatalf("Failed to write config: %v", err)
	}

	datDir := filepath.Join(projectRoot, "dat")
	request := RelayRequest{
		DatDir:     datDir,
		ConfigPath: configPath,
	}

	base64Request, err := base64EncodeRequest(request)
	if err != nil {
		t.Fatalf("Failed to encode request: %v", err)
	}

	response := ValidateConfig(base64Request)

	handleTestResponse(response, t)
}

func TestStartRelay(t *testing.T) {
	vmess := `xxx`

	vmessConfig, err := decodeVmessConfig(vmess)
	if err != nil {
		t.Fatalf("Failed to decode VMess: %v", err)
	}

	relayConfig := createTestConfig(vmessConfig)

	projectRoot, _ := filepath.Abs(".")
	configPath := filepath.Join(projectRoot, "config", "relay_config_run.json")

	err = writeConfigToFile(relayConfig, configPath)
	if err != nil {
		t.Fatalf("Failed to write config: %v", err)
	}

	datDir := filepath.Join(projectRoot, "dat")
	runRequest := RelayRequest{
		DatDir:     datDir,
		ConfigPath: configPath,
	}

	base64Request, err := base64EncodeRequest(runRequest)
	if err != nil {
		t.Fatalf("Failed to encode request: %v", err)
	}

	response := StartRelay(base64Request)

	handleTestResponse(response, t)
}

func TestEngineVersion(t *testing.T) {
	version := EngineVersion()

	decodedVersion, err := base64.StdEncoding.DecodeString(version)
	assert.NoError(t, err, "Failed to decode the version string")

	assert.NotEmpty(t, decodedVersion, "Engine version should not be empty")

	t.Log("Engine Version: ", string(decodedVersion))
}
