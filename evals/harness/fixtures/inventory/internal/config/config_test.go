package config

import "testing"

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDefaults(t *testing.T) {
	c, err := Load(env(nil))
	if err != nil || c.Addr != "127.0.0.1:8080" || c.CacheSize != 256 || c.DataFile != "" {
		t.Fatalf("Load = %+v, %v", c, err)
	}
}

func TestOverrides(t *testing.T) {
	c, err := Load(env(map[string]string{"INVENTORY_ADDR": ":9", "INVENTORY_CACHE_SIZE": "8", "INVENTORY_DATA": "x.json"}))
	if err != nil || c.Addr != ":9" || c.CacheSize != 8 || c.DataFile != "x.json" {
		t.Fatalf("Load = %+v, %v", c, err)
	}
}

func TestBadCacheSize(t *testing.T) {
	if _, err := Load(env(map[string]string{"INVENTORY_CACHE_SIZE": "zero"})); err == nil {
		t.Fatal("expected an error")
	}
}
