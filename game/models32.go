package game

import "math"

// Arkologie: verdrehter Turm aus Terrassen mit Gärten – Heim der Visionäre
func arkologie(b *MB, v int) {
	shell := hex(0xeceef0)
	floors := 15 + v%3*2
	fh := 0.34
	y := 0.05
	b.Cyl(1, 1, 0.94, y, y+0.36, 28, shell, MatPanel, true)
	b.Cyl(1, 1, 0.945, y+0.08, y+0.28, 28, mWhite, MatGlass, false)
	for k := 0; k < 9; k++ {
		a := float64(k) * math.Pi * 2 / 9
		b.Sphere(1+math.Cos(a)*0.8, y+0.44, 1+math.Sin(a)*0.8, 0.11, 0.1, 0.11, 0, 1, 5, 8, hex(0x4a8436), MatLeaf)
	}
	y += 0.36
	for f := 0; f < floors; f++ {
		t := float64(f) / float64(floors)
		rad := 0.70 - 0.24*t + 0.07*math.Sin(t*math.Pi*2+float64(v))
		// Grundriss: abgerundetes Dreieck, je Etage verdreht
		var core, rim [][2]float64
		rot := t*2.1 + float64(v)*0.8
		for k := 0; k < 24; k++ {
			a := float64(k) * math.Pi / 12
			r := rad * (1 + 0.16*math.Cos(3*a))
			c, s := math.Cos(a+rot), math.Sin(a+rot)
			core = append(core, [2]float64{1 + c*r*0.9, 1 + s*r*0.9})
			rim = append(rim, [2]float64{1 + c*r, 1 + s*r})
		}
		b.Prism(core, y, y+fh-0.07, mWhite, MatGlass, shell, MatPanel)
		b.Prism(rim, y+fh-0.07, y+fh, shell, MatPanel, shell, MatPanel)
		if f%3 == 1 {
			// Himmelsgarten an den Spitzen
			for q := 0; q < 3; q++ {
				a := float64(q)*math.Pi*2/3 + rot
				for j := -1; j <= 1; j++ {
					aa := a + float64(j)*0.2
					g := RGB{70, 126, 52}
					if (f+q+j)%2 == 0 {
						g = RGB{92, 146, 62}
					}
					b.Sphere(1+math.Cos(aa)*rad*1.06, y+fh+0.045, 1+math.Sin(aa)*rad*1.06, 0.075, 0.07, 0.075, 0, 1, 4, 7, g, MatLeaf)
				}
			}
		}
		y += fh
	}
	acc := []RGB{hex(0xff9ad8), mCyan, hex(0xffd88a), hex(0xb9a0ff)}[v%4]
	b.Cyl(1, 1, 0.40, y, y+0.03, 24, acc, MatEmit, false)
	b.Sphere(1, y+0.03, 1, 0.38, 0.34, 0.38, 0.5, 1, 8, 24, mWhite, MatGlass)
	b.Cyl(1, 1, 0.014, y+0.3, y+1.1, 6, mLight, MatMetal, true)
	b.Sphere(1, y+1.12, 1, 0.03, 0.03, 0.03, 0, 1, 4, 6, hex(0xff3030), MatEmit)
}

func gourmetModel(b *MB, acc RGB) {
	plinth(b, 2, 2)
	b.BoxC(0.2, 0.05, 0.25, 1.8, 0.72, 1.35, hex(0xf0e6d8), hex(0x8a5a40), MatPanel, MatPanel)
	b.Box(0.19, 0.16, 0.5, 1.81, 0.58, 1.36, mWhite, MatGlass)
	b.BoxC(0.35, 0.72, 0.35, 1.3, 1.12, 1.1, hex(0xf0e6d8), hex(0x8a5a40), MatPanel, MatPanel)
	b.Box(0.34, 0.8, 0.45, 1.31, 1.02, 1.11, mWhite, MatGlass)
	// Vordach und Terrasse mit Schirmen
	b.Box(0.15, 0.6, 1.35, 1.85, 0.64, 1.56, hex(0xc8543c), MatMatte)
	for k := 0; k < 3; k++ {
		x := 0.42 + 0.58*float64(k)
		b.Cyl(x, 1.74, 0.012, 0.05, 0.36, 5, mLight, MatMetal, false)
		b.Cone(x, 1.74, 0.17, 0, 0.32, 0.42, 10, []RGB{hex(0xe8dcc0), hex(0xc8543c)}[k%2], MatMatte, false)
		b.Cyl(x, 1.74, 0.08, 0.13, 0.145, 10, hex(0xe8e4da), MatMatte, true)
	}
	// Abzüge
	for k := 0; k < 2; k++ {
		b.Cyl(1.5+0.17*float64(k), 0.5, 0.06, 0.72, 1.35+0.12*float64(k), 10, mGraph, MatMetal, true)
	}
	b.Box(0.6, 1.14, 1.08, 1.05, 1.3, 1.11, hex(0xffb070), MatEmit)
}

func robotModel(b *MB, acc RGB) {
	plinth(b, 3, 2)
	b.BoxC(0.18, 0.05, 0.2, 2.1, 0.95, 1.55, mWhite, mGraph, MatPanel, MatPanel)
	b.Box(0.17, 0.42, 0.35, 2.11, 0.72, 1.56, mWhite, MatGlass)
	for k := 0; k < 4; k++ {
		x := 0.3 + 0.45*float64(k)
		b.BoxC(x, 0.95, 0.35, x+0.28, 1.12, 1.4, mLight, hex(0x203040), MatPanel, MatSolar)
	}
	// Montagehalle mit offenem Tor und Roboterarm
	b.BoxC(2.1, 0.05, 0.2, 2.85, 1.25, 1.2, mLight, acc, MatPanel, MatPanel)
	b.Box(2.86, 0.08, 0.4, 2.865, 0.85, 1.0, hex(0x1a222c), MatMetal)
	b.Cyl(2.45, 1.55, 0.12, 0.05, 0.16, 12, mGraph, MatMetal, true)
	b.Push(Translate(2.45, 0.16, 1.55).Mul(RotZ(0.35)))
	b.Cyl(0, 0, 0.05, 0, 0.55, 8, mOrange, MatPanel, true)
	b.Push(Translate(0, 0.55, 0).Mul(RotZ(-1.6)))
	b.Cyl(0, 0, 0.04, 0, 0.42, 8, mOrange, MatPanel, true)
	b.Pop()
	b.Pop()
	// fertige Androiden in Reih und Glied
	for k := 0; k < 5; k++ {
		x := 0.35 + 0.33*float64(k)
		b.BoxC(x-0.045, 0.05, 1.71, x+0.045, 0.23, 1.77, mWhite, mWhite, MatPanel, MatPanel)
		b.Sphere(x, 0.27, 1.74, 0.04, 0.045, 0.04, 0, 1, 5, 8, mWhite, MatPanel)
		b.Box(x-0.025, 0.265, 1.775, x+0.025, 0.28, 1.782, mCyan, MatEmit)
	}
}

func theaterModel(b *MB) {
	plinth(b, 3, 3)
	pink := hex(0xff70d0)
	b.Cyl(1.5, 1.5, 1.32, 0.05, 0.2, 36, hex(0xd8d2c8), MatPanel, true)
	b.Cyl(1.5, 1.5, 1.12, 0.2, 0.75, 36, mWhite, MatGlass, false)
	b.Cyl(1.5, 1.5, 1.2, 0.75, 0.85, 36, mWhite, MatPanel, true)
	b.Cyl(1.5, 1.5, 1.205, 0.78, 0.81, 36, pink, MatEmit, false)
	b.Sphere(1.5, 0.85, 1.5, 1.05, 0.72, 1.05, 0.5, 1, 12, 36, hex(0xe8ecf2), MatPanel)
	// geschwungene Rippen über der Kuppel
	for k := 0; k < 6; k++ {
		a := float64(k) * math.Pi / 3
		b.Push(Translate(1.5, 0.85, 1.5).Mul(RotY(a)))
		for j := 0; j < 7; j++ {
			t0, t1 := float64(j)/7*math.Pi/2, float64(j+1)/7*math.Pi/2
			p := func(t, r, z float64) V3 { return V3{math.Cos(t) * r * 1.09, math.Sin(t) * r * 0.76, z} }
			b.Quad(p(t0, 1, -0.05), p(t1, 1, -0.05), p(t1, 1, 0.05), p(t0, 1, 0.05), pink.Mul(0.55), MatPanel)
			b.Quad(p(t0, 1, 0.05), p(t1, 1, 0.05), p(t1, 1, -0.05), p(t0, 1, -0.05), pink.Mul(0.55), MatPanel)
		}
		b.Pop()
	}
	// Hologramm über dem Dach
	b.Cyl(1.5, 1.5, 0.16, 1.55, 1.64, 16, mGraph, MatMetal, true)
	for k := 0; k < 3; k++ {
		b.Cyl(1.5, 1.5, 0.12+0.13*float64(k), 1.85+0.17*float64(k), 1.868+0.17*float64(k), 24, []RGB{pink, mCyan, hex(0xb9a0ff)}[k], MatEmit, false)
	}
	// Eingang mit Anzeigetafel
	b.Box(1.1, 0.05, 2.62, 1.9, 0.55, 2.86, hex(0xd8d2c8), MatPanel)
	b.Box(1.2, 0.28, 2.861, 1.8, 0.5, 2.87, pink, MatAd)
}
