package main

import "C"

func main() {}

//export CGoSetupResolver
func CGoSetupResolver(base64Text *C.char) *C.char {
	text := C.GoString(base64Text)
	return C.CString(SetupResolver(text))
}

//export CGoClearResolver
func CGoClearResolver() *C.char {
	return C.CString(ClearResolver())
}

//export CGoStartRelayFromConfig
func CGoStartRelayFromConfig(base64Text *C.char) *C.char {
	text := C.GoString(base64Text)
	return C.CString(StartRelayFromConfig(text))
}

//export CGoFindOpenPorts
func CGoFindOpenPorts(count int) *C.char {
	return C.CString(FindOpenPorts(count))
}

//export CGoParseLinksToConfig
func CGoParseLinksToConfig(base64Text *C.char) *C.char {
	text := C.GoString(base64Text)
	return C.CString(ParseLinksToConfig(text))
}

//export CGoExportConfigToLinks
func CGoExportConfigToLinks(base64Text *C.char) *C.char {
	text := C.GoString(base64Text)
	return C.CString(ExportConfigToLinks(text))
}

//export CGoIndexRegionData
func CGoIndexRegionData(base64Text *C.char) *C.char {
	text := C.GoString(base64Text)
	return C.CString(IndexRegionData(text))
}

//export CGoLoadRegionFiles
func CGoLoadRegionFiles(base64Text *C.char) *C.char {
	text := C.GoString(base64Text)
	return C.CString(LoadRegionFiles(text))
}

//export CGoMeasureLatency
func CGoMeasureLatency(base64Text *C.char) *C.char {
	text := C.GoString(base64Text)
	return C.CString(MeasureLatency(text))
}

//export CGoFetchMetrics
func CGoFetchMetrics(base64Text *C.char) *C.char {
	text := C.GoString(base64Text)
	return C.CString(FetchMetrics(text))
}

//export CGoValidateConfig
func CGoValidateConfig(base64Text *C.char) *C.char {
	text := C.GoString(base64Text)
	return C.CString(ValidateConfig(text))
}

//export CGoStartRelay
func CGoStartRelay(base64Text *C.char) *C.char {
	text := C.GoString(base64Text)
	return C.CString(StartRelay(text))
}

//export CGoHaltRelay
func CGoHaltRelay() *C.char {
	return C.CString(HaltRelay())
}

//export CGoEngineVersion
func CGoEngineVersion() *C.char {
	return C.CString(EngineVersion())
}

//export CGoBuildLookupCache
func CGoBuildLookupCache(base64Text *C.char) *C.char {
	text := C.GoString(base64Text)
	return C.CString(BuildLookupCache(text))
}
