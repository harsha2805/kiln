package model

import "testing"

func TestXdebugOf(t *testing.T) {
	x := XdebugOf("zend_extension=xdebug\nxdebug.mode = debug\n;xdebug.client_port = 9000\n", nil)
	if *x != (Xdebug{Mode: "debug", Start: "default", Port: "9003"}) {
		t.Errorf("XdebugOf = %+v", *x)
	}
	x = XdebugOf("xdebug.mode = debug\nxdebug.start_with_request = trigger\n", map[string]string{"xdebug.mode": "debug,develop"})
	if x.Mode != "debug,develop" || x.Start != "trigger" {
		t.Errorf("stack.toml should win: %+v", *x)
	}
}
