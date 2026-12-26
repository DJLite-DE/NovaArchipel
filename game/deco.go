package game

import "math"

// Automatische Stadtverzierung: freie Kacheln neben Häusern und Straßen werden zu
// Plätzen, Gärten, Spielplätzen oder Parkplätzen. Reine Optik – alles bleibt bebaubar.

const (
	lotNone = iota
	lotPlaza
	lotGarden
	lotPlay
	lotParking
	lotStorage
)

func (r *Renderer) cityLots(w *World) []uint8 {
	out := make([]uint8, w.N*w.N)
	if w.Moon || r.game == nil || !Opt.GroundDetail {
		return out
	}
	kind := map[int32]int{}
	for _, b := range r.game.allBuildings() {
		k := 0
		switch {
		case b.T == BHouse && b.Tier < 2:
			k = 1
		case b.T == BHouse || b.T == BKomm || b.T == BMedi || b.T == BLabor || b.T == BTheater:
			k = 3
		case BTypes[b.T].Out >= 0 && b.T != BAlgen && b.T != BKaffeePl && b.T != BFaserPl:
			k = 2
		case b.T == BLager || b.T == BKontor || b.T == BWerft:
			k = 4
		}
		kind[int32(b.ID+1)] = k
	}
	n := w.N
	for y := 1; y < n-1; y++ {
		for x := 1; x < n-1; x++ {
			i := w.Idx(x, y)
			if w.Occ[i] != 0 || w.Road[i] || w.Dep[i] != 0 || (w.Terr[i] != TGrass && w.Terr[i] != TSand) {
				continue
			}
			road, home, work, high, depot := false, 0, 0, 0, 0
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
				j := w.Idx(x+d[0], y+d[1])
				if w.Road[j] && (d[0] == 0 || d[1] == 0) {
					road = true
				}
				switch kind[w.Occ[j]] {
				case 1:
					home++
				case 2:
					work++
				case 3:
					high++
				case 4:
					depot++
				}
			}
			h := hash2(x, y, 501)
			switch {
			case high > 0 && h < 0.8:
				out[i] = lotPlaza
			case work > 0 && h < 0.65:
				out[i] = lotStorage
			case home > 0 && road && h < 0.22:
				out[i] = lotParking
			case home > 0 && h < 0.30:
				out[i] = lotPlay
			case home > 0 && h < 0.9:
				out[i] = lotGarden
			case depot > 0 && h < 0.22:
				out[i] = lotStorage
			case depot > 0 && h < 0.6:
				out[i] = lotGarden
			}
		}
	}
	return out
}

func (r *Renderer) buildDeco(b *MB, w *World) {
	lot := r.cityLots(w)
	n := w.N
	at := func(x, y int) uint8 {
		if !w.In(x, y) {
			return 0
		}
		return lot[w.Idx(x, y)]
	}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			k := lot[w.Idx(x, y)]
			if k == 0 {
				continue
			}
			fx, fy := float64(x), float64(y)
			hq := func(a, c float64) float64 { return w.HeightAt(a, c) + 0.02 }
			flat := func(x0, z0, x1, z1 float64, col RGB, mat int, dy float64) {
				drape(b, w, x0, z0, x1, z1, col, mat, 0.02+dy)
			}
			box := func(x0, z0, x1, z1, y0, y1 float64, col RGB, mat int) {
				g := hq((x0+x1)/2, (z0+z1)/2)
				b.Box(x0, g+y0-0.03, z0, x1, g+y1, z1, col, mat)
			}
			bush := func(cx, cz, rad float64) {
				g := hq(cx, cz)
				b.Sphere(cx, g+rad*0.5, cz, rad, rad*0.85, rad, 0, 1, 5, 8, mGreen.Mul(0.8+hash2(x, y, int(cx*50))*0.35), MatLeaf)
			}
			tree := func(cx, cz, s float64) {
				g := hq(cx, cz)
				b.Cone(cx, cz, 0.03*s, 0.018*s, g, g+0.34*s, 6, hex(0x6a4a30), MatMatte, false)
				b.Sphere(cx, g+0.48*s, cz, 0.2*s, 0.18*s, 0.2*s, 0, 1, 6, 9, hex(0x4a8436), MatLeaf)
				b.Sphere(cx+0.07*s, g+0.6*s, cz+0.04*s, 0.12*s, 0.11*s, 0.12*s, 0, 1, 5, 8, hex(0x5a9640), MatLeaf)
			}
			h2 := hash2(x, y, 502)
			switch k {
			case lotPlaza:
				flat(fx, fy, fx+1, fy+1, hex(0xcfc6b6), MatPave, 0)
				switch {
				case h2 < 0.4: // Baum im Beet mit Sitzrand
					box(fx+0.25, fy+0.25, fx+0.75, fy+0.75, 0, 0.07, hex(0xb8b2a6), MatMatte)
					flat(fx+0.29, fy+0.29, fx+0.71, fy+0.71, hex(0x4a3a28), MatMatte, 0.072)
					tree(fx+0.5, fy+0.5, 1.15)
				case h2 < 0.6: // Café mit Sonnenschirmen
					for q := 0; q < 3; q++ {
						cx, cz := fx+0.25+0.27*float64(q), fy+0.3+0.4*float64(q%2)
						g := hq(cx, cz)
						b.Cyl(cx, cz, 0.008, g, g+0.2, 5, mLight, MatMetal, false)
						b.Cone(cx, cz, 0.12, 0, g+0.18, g+0.24, 8, []RGB{hex(0xe8dcc0), hex(0xc8543c), hex(0x3a7a86)}[(x+y+q)%3], MatMatte, false)
						b.Cyl(cx, cz, 0.05, g+0.055, g+0.065, 8, hex(0xe8e4da), MatMatte, true)
					}
				case h2 < 0.75: // Brunnen
					g := hq(fx+0.5, fy+0.5)
					b.Cyl(fx+0.5, fy+0.5, 0.3, g, g+0.07, 18, hex(0xc4beb2), MatMatte, true)
					b.Cyl(fx+0.5, fy+0.5, 0.25, g+0.07, g+0.074, 18, hex(0x3ac6d8), MatWaterP, true)
					b.Cyl(fx+0.5, fy+0.5, 0.035, g+0.07, g+0.2, 8, hex(0xc4beb2), MatMatte, true)
				default: // Hecken in Kübeln
					for q := 0; q < 2; q++ {
						z := fy + 0.2 + 0.55*float64(q)
						box(fx+0.15, z, fx+0.85, z+0.1, 0, 0.06, hex(0x8a8478), MatMatte)
						box(fx+0.17, z+0.015, fx+0.83, z+0.085, 0.06, 0.15, hex(0x4f8a3a), MatLeaf)
					}
				}
			case lotGarden:
				// Trittplatten, Büsche, ab und zu Hecke zum Nachbarn
				if h2 < 0.5 {
					for q := 0; q < 4; q++ {
						cx := fx + 0.14 + 0.25*float64(q)
						cz := fy + 0.5 + 0.12*math.Sin(float64(q)*1.7+h2*9)
						flat(cx-0.07, cz-0.06, cx+0.07, cz+0.06, hex(0xc0b8a8), MatPave, 0.004)
					}
				}
				for q := 0; q < 2+int(h2*3); q++ {
					bush(fx+0.12+0.76*hash2(x*3+q, y, 503), fy+0.12+0.76*hash2(x, y*3+q, 504), 0.06+0.05*hash2(x, y, 505+q))
				}
				if h2 > 0.55 {
					tree(fx+0.3+0.4*hash2(x, y, 506), fy+0.3+0.4*hash2(x, y, 507), 0.9+0.4*h2)
				}
				if at(x+1, y) != lotGarden && w.In(x+1, y) && w.Road[w.Idx(x+1, y)] {
					box(fx+0.92, fy, fx+0.98, fy+1, 0, 0.11, hex(0x4a7f38), MatLeaf)
				}
				if at(x, y+1) != lotGarden && w.In(x, y+1) && w.Road[w.Idx(x, y+1)] {
					box(fx, fy+0.92, fx+1, fy+0.98, 0, 0.11, hex(0x4a7f38), MatLeaf)
				}
			case lotPlay:
				flat(fx+0.06, fy+0.06, fx+0.94, fy+0.94, hex(0xd8c090), MatMatte, 0)
				g := hq(fx+0.5, fy+0.5)
				// Klettergerüst mit Rutsche
				for _, q := range [][2]float64{{0.2, 0.2}, {0.42, 0.2}, {0.2, 0.42}, {0.42, 0.42}} {
					b.Cyl(fx+q[0], fy+q[1], 0.012, g, g+0.3, 5, hex(0xd84a3a), MatMetal, true)
				}
				b.Box(fx+0.18, g+0.17, fy+0.18, fx+0.44, g+0.19, fy+0.44, hex(0xe8b03a), MatMatte)
				b.Quad(V3{fx + 0.44, g + 0.19, fy + 0.25}, V3{fx + 0.44, g + 0.19, fy + 0.37}, V3{fx + 0.74, g + 0.02, fy + 0.37}, V3{fx + 0.74, g + 0.02, fy + 0.25}, hex(0x3a8ad0), MatPanel)
				b.Sphere(fx+0.68, g+0.03, fy+0.7, 0.05, 0.05, 0.05, 0, 1, 5, 8, hex(0xe06a30), MatMatte)
				bush(fx+0.15, fy+0.82, 0.08)
			case lotParking:
				flat(fx, fy, fx+1, fy+1, hex(0x3c434d), MatAsphalt, 0)
				for q := 0; q < 4; q++ {
					z := fy + 0.05 + 0.3*float64(q)
					flat(fx+0.12, z-0.008, fx+0.88, z+0.008, hex(0xe8e8e8), MatPaint, 0.004)
					if q < 3 && hash2(x+q, y, 508) < 0.7 {
						parkedCar(b, fx+0.5, hq(fx+0.5, z+0.15), z+0.15, []RGB{hex(0xd8dce0), hex(0x2c3640), hex(0xa8382c), hex(0x3a6a8a), hex(0xc8b890)}[(x*3+y+q)%5])
					}
				}
			case lotStorage:
				flat(fx, fy, fx+1, fy+1, hex(0x8c8a84), MatPave, 0)
				cc := []RGB{hex(0xb8603a), hex(0x3a7a86), hex(0xb0b4b8), hex(0x7a8a4a)}
				for q := 0; q < 3; q++ {
					if hash2(x+q*7, y, 509) < 0.35 {
						continue
					}
					z := fy + 0.12 + 0.28*float64(q)
					box(fx+0.15, z, fx+0.8, z+0.2, 0, 0.2, cc[(x+y*3+q)%4], MatMetal)
					if hash2(x+q, y, 510) < 0.35 {
						box(fx+0.18, z, fx+0.83, z+0.2, 0.23, 0.42, cc[(x+y*5+q+1)%4], MatMetal)
					}
				}
			}
		}
	}
}

// Mondstraße: verdichtete Piste mit Druckröhre (Rippenbögen) darüber
func (r *Renderer) moonRoad(b *MB, w *World, x, y int, conn [4]bool, q func(x0, z0, x1, z1 float64, col RGB, mat int, dy float64)) {
	fx, fy := float64(x), float64(y)
	q(fx, fy, fx+1, fy+1, hex(0x7c7a76), MatPave, 0)
	q(fx+0.2, fy+0.2, fx+0.8, fy+0.8, hex(0x44464a), MatAsphalt, 0.004)
	rib := func(cx, cz float64, alongX bool) {
		g := w.HeightAt(cx, cz)
		const seg = 7
		for k := 0; k < seg; k++ {
			a0, a1 := math.Pi*float64(k)/seg, math.Pi*float64(k+1)/seg
			p := func(a, rad, o float64) V3 {
				c, s := math.Cos(a)*rad, math.Sin(a)*rad*0.95
				if alongX {
					return V3{cx + o, g + s, cz + c}
				}
				return V3{cx + c, g + s, cz + o}
			}
			b.Quad(p(a0, 0.36, -0.03), p(a0, 0.36, 0.03), p(a1, 0.36, 0.03), p(a1, 0.36, -0.03), hex(0xe4e8ec), MatPanel)
			b.Quad(p(a0, 0.36, 0.03), p(a0, 0.33, 0.03), p(a1, 0.33, 0.03), p(a1, 0.36, 0.03), hex(0xb8bcc2), MatPanel)
			b.Quad(p(a0, 0.36, -0.03), p(a0, 0.33, -0.03), p(a1, 0.33, -0.03), p(a1, 0.36, -0.03), hex(0xb8bcc2), MatPanel)
		}
	}
	for k, c := range conn {
		if !c {
			continue
		}
		switch k {
		case 0:
			q(fx, fy+0.2, fx+0.2, fy+0.8, hex(0x44464a), MatAsphalt, 0.004)
			q(fx, fy+0.17, fx+0.2, fy+0.19, mCyan, MatPaint, 0.008)
			q(fx, fy+0.81, fx+0.2, fy+0.83, mCyan, MatPaint, 0.008)
			rib(fx+0.12, fy+0.5, true)
		case 1:
			q(fx+0.8, fy+0.2, fx+1, fy+0.8, hex(0x44464a), MatAsphalt, 0.004)
			q(fx+0.8, fy+0.17, fx+1, fy+0.19, mCyan, MatPaint, 0.008)
			q(fx+0.8, fy+0.81, fx+1, fy+0.83, mCyan, MatPaint, 0.008)
			rib(fx+0.62, fy+0.5, true)
		case 2:
			q(fx+0.2, fy, fx+0.8, fy+0.2, hex(0x44464a), MatAsphalt, 0.004)
			rib(fx+0.5, fy+0.12, false)
		case 3:
			q(fx+0.2, fy+0.8, fx+0.8, fy+1, hex(0x44464a), MatAsphalt, 0.004)
			rib(fx+0.5, fy+0.62, false)
		}
	}
}

func parkedCar(b *MB, x, y, z float64, col RGB) {
	b.Push(Translate(x, y, z))
	b.Prism([][2]float64{{-0.19, -0.075}, {0.15, -0.08}, {0.21, -0.03}, {0.21, 0.03}, {0.15, 0.08}, {-0.19, 0.075}}, 0.025, 0.075, col, MatPanel, col, MatPanel)
	b.Prism([][2]float64{{-0.13, -0.06}, {0.08, -0.06}, {0.12, 0}, {0.08, 0.06}, {-0.13, 0.06}}, 0.075, 0.115, hex(0x141c24), MatPanel, col.Mul(0.9), MatPanel)
	b.Box(-0.192, 0.045, -0.06, -0.188, 0.055, 0.06, hex(0xc02020), MatPaint)
	b.Pop()
}

// Wohnkuppeln der Mondbasis
func moonHouse(v, tier int) *MB {
	b := NewMB()
	shell, trim := hex(0xe2e4e6), hex(0x9aa0a8)
	acc := []RGB{mWarm, mTeal, hex(0xe8c860), mOrange}[v%4]
	b.BoxC(0.02, -0.8, 0.02, 1.98, 0.03, 1.98, hex(0x77746f), hex(0x9a9790), MatMatte, MatMatte)
	dome := func(x, z, rad, hy float64) {
		b.Cyl(x, z, rad*1.07, 0.03, 0.03+hy, 28, shell, MatPanel, true)
		b.Cyl(x, z, rad*1.075, 0.03+hy*0.55, 0.03+hy*0.72, 28, acc, MatPaint, false)
		b.Sphere(x, 0.03+hy, z, rad, rad*0.86, rad, 0.5, 1, 12, 32, mWhite, MatDome)
		b.Cyl(x, z, rad*0.14, 0.03+hy+rad*0.83, 0.03+hy+rad*0.9, 12, trim, MatMetal, true)
	}
	tube := func(x0, z0, x1, z1, rad float64) {
		dx, dz := x1-x0, z1-z0
		l := math.Hypot(dx, dz)
		b.Push(Translate(x0, 0.03+rad*0.8, z0).Mul(RotY(-math.Atan2(dz, dx))).Mul(RotZ(-math.Pi / 2)))
		b.Cyl(0, 0, rad, 0, l, 12, shell, MatPanel, true)
		for t := 0.12; t < l; t += 0.16 {
			b.Cyl(0, 0, rad*1.1, t, t+0.035, 12, trim, MatMetal, true)
		}
		b.Pop()
	}
	lock := func(x, z float64) {
		b.Box(x-0.11, 0.03, z-0.13, x+0.11, 0.27, z+0.13, shell, MatPanel)
		b.Box(x-0.06, 0.05, z+0.13, x+0.06, 0.22, z+0.135, hex(0x30363e), MatMetal)
		b.Box(x-0.05, 0.235, z+0.13, x+0.05, 0.25, z+0.137, hex(0xffd8a0), 9)
	}
	switch tier {
	case 0:
		dome(0.95, 0.9, 0.62, 0.16)
		lock(0.95, 1.62)
		b.Cyl(1.72, 0.4, 0.13, 0.03, 0.42, 12, shell, MatPanel, true)
		b.Sphere(1.72, 0.42, 0.4, 0.13, 0.09, 0.13, 0.5, 1, 4, 12, shell, MatPanel)
		dish(b, 1.65, 0.03, 1.55, 0.12, float64(v))
	case 1:
		tube(0.75, 0.75, 1.45, 1.45, 0.12)
		tube(0.75, 0.75, 1.5, 0.5, 0.1)
		dome(0.72, 0.74, 0.56, 0.2)
		dome(1.45, 1.42, 0.4, 0.16)
		dome(1.58, 0.48, 0.28, 0.12)
		lock(0.5, 1.6)
		b.Box(0.3, 0.03, 1.72, 0.9, 0.05, 1.92, mDarkG, MatSolar)
	default:
		dome(1.0, 1.0, 0.82, 0.3)
		// Mittelturm mit Aussichtsring durchstößt die Kuppel
		h := 2.0 + 0.3*float64(v%3)
		b.Cyl(1, 1, 0.17, 0.3, h, 16, shell, MatPanel, true)
		b.Cone(1, 1, 0.17, 0.36, h, h+0.12, 20, shell, MatPanel, false)
		b.Cyl(1, 1, 0.36, h+0.12, h+0.3, 20, mWhite, MatGlass, false)
		b.Cyl(1, 1, 0.38, h+0.3, h+0.35, 20, trim, MatPanel, true)
		b.Cyl(1, 1, 0.012, h+0.35, h+0.85, 5, mLight, MatMetal, true)
		b.Sphere(1, h+0.87, 1, 0.03, 0.03, 0.03, 0, 1, 4, 6, hex(0xff3030), MatEmit)
		lock(1.0, 1.86)
		for _, q := range [][2]float64{{0.18, 0.18}, {1.82, 0.18}, {0.18, 1.82}, {1.82, 1.82}} {
			b.Cyl(q[0], q[1], 0.1, 0.03, 0.34, 10, shell, MatMetal, true)
		}
	}
	return b
}
