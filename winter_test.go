package main

import "testing"

func TestVehicleWinterSigns(t *testing.T) {
	for _, width := range []int{1280, 1920, 2560} {
		h := width * 9 / 16
		f := frame{make([]byte, width*h*4), width, h}
		rect := func(x, y, w, h int, c [3]byte) {
			for i := x * width / 1920; i < (x+w)*width/1920; i++ {
				for j := y * width / 1920; j < (y+h)*width/1920; j++ {
					copy(f.pixels[(j*width+i)*4:], c[:])
				}
			}
		}
		scarlet, gold, light := [3]byte{35, 44, 220}, [3]byte{25, 174, 236}, [3]byte{245, 245, 245}
		rect(50, 99, 16, 16, gold)
		rect(33, 117, 52, 52, [3]byte{31, 114, 4})
		rect(38, 133, 38, 5, gold)
		rect(2, 173, 113, 11, light)
		rect(48, 146, 7, 7, scarlet)
		if f.winter() != "" {
			t.Fatal("ornament")
		}
		rect(88, 100, 11, 11, scarlet)
		if f.winter() != "Метка у ёлки" {
			t.Fatal("badge", width)
		}
		rect(1346, 315, 32, 32, scarlet)
		rect(1357, 323, 10, 11, light)
		rect(737, 322, 210, 18, light)
		for _, y := range []int{391, 550} {
			rect(565, y, 6, 148, scarlet)
			rect(689, y, 6, 148, scarlet)
		}
		if f.winter() != "Зимний пропуск открыт" {
			t.Fatal("pass", width, f.winter())
		}
	}
}
