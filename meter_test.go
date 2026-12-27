package main

import "testing"

func TestWindowsServicesMeter(t *testing.T) {
	for s, want := range map[string]metrics{
		"Render: 53 3/ s 4 8 msec PhysicsStep: 129. gms of RTT Dulu Ping 78 ms": {FPS: "53.3", RTT: "129.9", Ping: "78"},
		"FPS: 144 Ping 36 ms": {FPS: "144", Ping: "36"},
		"Render . . . . . . . : 53 . 3 / s (129, 9 m s of RTT)":                                                                    {FPS: "53.3", RTT: "129.9"},
		"Physics......: 59.8/s 6.2 msec 33%\nPhysicsStep..: 2.9ms (7.8 steps, 129.9ms of RTT)\nRender.......: 53.3/s 4.8 msec 25%": {FPS: "53.3", RTT: "129.9"},
		"FRM Target Time: frame 34.0 render 26\nScheduler Render: 58.5/s 4.2 msec 24%":                                             {FPS: "58.5"},
		"Data Ping: 78,5 ms": {Ping: "78.5"},
		"PhysicsReal: 59.8/s Heartbeat: 53.6/s FRM render 26": {},
	} {
		if got := parseMeter(s); got != want {
			t.Errorf("%q: %+v", s, got)
		}
	}
}
