package db

import (
	"strings"
	"testing"
)

func TestClarksonAddress(t *testing.T) {
	for address, want := range map[string]string{
		"u:p@unix(/tmp/mysql.sock)/clarkson": "only tcp",
		"not an address":                     "invalid DSN",
	} {
		if _, err := openClarkson(address); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", address, err, want)
		}
	}
	config, err := clarksonConfig("u:p@tcp(127.0.0.1:3306)/clarkson?parseTime=True&allowAllFiles=true")
	if err != nil || config.AllowAllFiles || !config.ParseTime {
		t.Errorf("config = %+v, %v", config, err)
	}
}
