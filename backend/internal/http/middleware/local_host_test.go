package middleware

import "testing"

func TestIsLoopbackHost(t *testing.T) {
	yes := []string{
		"localhost",
		"localhost:8080",
		"LOCALHOST.",
		"app.localhost:3000",
		"127.0.0.1",
		"127.0.0.1:8080",
		"127.42.0.1",
		"::1",
		"[::1]:8080",
	}
	for _, h := range yes {
		if !IsLoopbackHost(h) {
			t.Errorf("expected %q to be loopback", h)
		}
	}
	no := []string{
		"",
		"localhost.evil.com",
		"127.0.0.1.nip.io",
		"0.0.0.0:8080",
		"192.168.1.10:8080",
		"example.com",
		"[::1].evil.com",
	}
	for _, h := range no {
		if IsLoopbackHost(h) {
			t.Errorf("expected %q NOT to be loopback", h)
		}
	}
}
