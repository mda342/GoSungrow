package iSolarCloud

import (
	"strings"
	"time"
)

//goland:noinspection SpellCheckingInspection
const (
	DefaultHost      = "https://augateway.isolarcloud.com"
	DefaultApiAppKey = "B0455FBE7AA0328DB57B59AA729F05D8"
	LegacyApiAppKey  = "93D72E60331ABDCDC7B39ADC2D1F32B3"
	DefaultTimeout   = time.Second * 30
)

// NormalizeApiAppKey maps the legacy appkey saved by older add-on options to
// the web appkey required by the encrypted iSolarCloud API.
func NormalizeApiAppKey(appkey string) string {
	if strings.EqualFold(strings.TrimSpace(appkey), LegacyApiAppKey) {
		return DefaultApiAppKey
	}
	return appkey
}
