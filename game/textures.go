package game

import (
	"math"
	"runtime"
	"sync"
	"unsafe"
)

// Oberflächentexturen: werden beim Start berechnet (kachelbar) und als Textur-Array
// mit Mipmaps geladen. Farbe = Faktor (0,5 = unverändert), Alpha = Höhe.
// Zweites Array: Normale (xy) + Rauheit.

const (
	TexGrass = iota
	TexRock
	TexSand
	TexAsphalt
	TexPaving
	TexFacade
	TexMetal
	TexRoof
	NumTex
)

const texN = 512

const (
	GL_TEXTURE_2D_ARRAY       = 0x8C1A
	GL_LINEAR_MIPMAP_LINEAR   = 0x2703
	GL_REPEAT                 = 0x2901
	GL_TEXTURE_MAX_ANISOTROPY = 0x84FE
)

// periodisches Wertrauschen, p = Zellen je Kachel
func tnoise(u, v float64, p, seed int) float64 {
	x, y := u*float64(p), v*float64(p)
	xi, yi := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := smooth(x-float64(xi)), smooth(y-float64(yi))
	w := func(a int) int { return ((a % p) + p) % p }
	a := hash2(w(xi), w(yi), seed)
	b := hash2(w(xi+1), w(yi), seed)
	c := hash2(w(xi), w(yi+1), seed)
	d := hash2(w(xi+1), w(yi+1), seed)
	return (a*(1-fx)+b*fx)*(1-fy) + (c*(1-fx)+d*fx)*fy
}

func pfbm(u, v float64, p, oct, seed int) float64 {
	s, a, n := 0.0, 0.5, 0.0
	for i := 0; i < oct; i++ {
		s += a * tnoise(u, v, p, seed+i*17)
		n += a
		a *= 0.5
		p *= 2
	}
	return s / n
}

// Voronoi (periodisch): Abstand zum nächsten und zweitnächsten Punkt, Zellen-Zufall
func pvoro(u, v float64, p, seed int) (d1, d2, id float64) {
	x, y := u*float64(p), v*float64(p)
	xi, yi := int(math.Floor(x)), int(math.Floor(y))
	d1, d2 = 9, 9
	for j := -1; j <= 1; j++ {
		for i := -1; i <= 1; i++ {
			cx, cy := ((xi+i)%p+p)%p, ((yi+j)%p+p)%p
			px := float64(xi+i) + hash2(cx, cy, seed)
			py := float64(yi+j) + hash2(cx, cy, seed+1)
			d := math.Hypot(px-x, py-y)
			if d < d1 {
				d2, d1, id = d1, d, hash2(cx, cy, seed+2)
			} else if d < d2 {
				d2 = d
			}
		}
	}
	return
}

type texel struct{ r, g, b, h, rough float64 }

func texSample(t int, u, v float64) texel {
	switch t {
	case TexGrass:
		n := pfbm(u, v, 6, 5, 11)
		fine := pfbm(u, v, 64, 3, 12)
		// Halme: gestrecktes, verdrehtes Rauschen
		w := pfbm(u, v, 8, 2, 13) * 0.05
		bl := math.Max(tnoise(u+w, v*0.25, 128, 14), tnoise(u*0.25, v+w, 128, 15))
		h := 0.35*n + 0.25*fine + 0.4*bl
		k := 0.5 + (h-0.55)*0.85
		dry := smoothstepF(0.52, 0.75, pfbm(u, v, 10, 3, 16))
		return texel{k * (1 + 0.35*dry), k * (1 + 0.06*dry), k * (0.95 - 0.15*dry), h, 0.95}
	case TexRock:
		wa := (pfbm(u, v, 4, 4, 21) - 0.5) * 0.35
		strat := pfbm(u+wa*0.3, v+wa, 4, 6, 22)
		rid := 1 - math.Abs(pfbm(u+wa*0.4, v+wa*0.4, 5, 6, 26)*2-1)
		rid = rid * rid
		rid2 := 1 - math.Abs(pfbm(u, v+wa, 14, 4, 27)*2-1)
		d1, d2, id := pvoro(u+wa*0.6, v+wa*0.9, 9, 23)
		fr := smoothstepF(0, 0.22, d2-d1)
		gr := tnoise(u, v, 200, 28)
		h := 0.35*strat + 0.30*rid + 0.16*rid2 + 0.09*id + 0.06*fr + 0.04*gr
		k := 0.20 + 0.58*h + 0.05*(id-0.5)
		return texel{k * 1.03, k, k * 0.95, h, 0.9}
	case TexSand:
		wa := pfbm(u, v, 5, 3, 31) * 0.35
		rip := 0.5 + 0.5*math.Sin((v+wa*0.35)*2*math.Pi*22)
		gr := tnoise(u, v, 256, 32)
		big := pfbm(u, v, 4, 4, 33)
		h := 0.45*rip*big*1.4 + 0.2*gr + 0.25*big
		k := 0.42 + 0.13*h + 0.05*(gr-0.5) + 0.04*(big-0.5)
		return texel{k, k * 0.99, k * 0.97, h, 0.92}
	case TexAsphalt:
		gr := tnoise(u, v, 256, 41)
		gr2 := tnoise(u, v, 128, 42)
		big := pfbm(u, v, 4, 4, 43)
		d1, d2, _ := pvoro(u+0.05*big, v+0.05*big, 3, 44)
		crack := smoothstepF(0, 0.012, d2-d1)
		patch := smoothstepF(0.58, 0.62, big)
		h := 0.5*gr + 0.3*gr2 + 0.2*crack
		k := 0.36 + 0.16*(gr-0.5) + 0.10*gr2 + 0.16*(big-0.5) - 0.06*patch
		k *= 0.72 + 0.28*crack
		return texel{k, k, k * 1.01, h, 0.88 - 0.12*patch}
	case TexPaving:
		// versetzte Platten
		const n = 8.0
		y := v * n
		row := math.Floor(y)
		x := u*n/2 + 0.5*math.Mod(row, 2)
		cx := int(math.Floor(x)) % 4
		fx, fy := x-math.Floor(x), y-row
		e := math.Min(math.Min(fx, 1-fx)*2, math.Min(fy, 1-fy))
		joint := smoothstepF(0.015, 0.06, e)
		id := hash2(cx, int(row), 51)
		gr := pfbm(u, v, 48, 3, 52)
		st := pfbm(u, v, 5, 4, 53)
		h := joint*(0.75+0.1*id) + 0.12*gr
		k := (0.40 + 0.10*id + 0.08*(gr-0.5) + 0.12*(st-0.5)) * (0.55 + 0.45*joint)
		return texel{k * 1.01, k, k * 0.98, h, 0.75}
	case TexFacade:
		// Betonpaneele mit Fugen und Wetterspuren
		x, y := u*4, v*4
		fx, fy := x-math.Floor(x), y-math.Floor(y)
		e := math.Min(math.Min(fx, 1-fx), math.Min(fy, 1-fy))
		joint := smoothstepF(0.008, 0.022, e)
		id := hash2(int(x), int(y), 61)
		gr := pfbm(u, v, 40, 3, 62)
		// Schlieren laufen senkrecht nach unten
		str := pfbm(u, v*0.0+0.3, 64, 3, 63)*0.6 + pfbm(u, v, 6, 3, 64)*0.4
		str = smoothstepF(0.5, 0.75, str) * (0.3 + 0.7*fy)
		bolt := 0.0
		for _, q := range [][2]float64{{0.08, 0.08}, {0.92, 0.08}, {0.08, 0.92}, {0.92, 0.92}} {
			bolt = math.Max(bolt, 1-smoothstepF(0.012, 0.022, math.Hypot(fx-q[0], fy-q[1])))
		}
		h := joint*0.8 + 0.08*gr - bolt*0.3
		k := (0.485 + 0.035*(id-0.5)*2 + 0.05*(gr-0.5)) * (0.62 + 0.38*joint) * (1 - 0.16*str) * (1 - 0.35*bolt)
		return texel{k * (1 + 0.03*str), k, k * (1 - 0.04*str), h, 0.6 + 0.2*str}
	case TexMetal:
		// Trapezblech mit Kratzern und Rostansatz
		w := math.Mod(u*24, 1)
		pr := smoothstepF(0.05, 0.2, w) - smoothstepF(0.55, 0.7, w)
		br := tnoise(u, v*0.06, 256, 71)
		ru := smoothstepF(0.60, 0.78, pfbm(u, v, 7, 5, 72))
		sm := math.Mod(v*3, 1)
		seam := smoothstepF(0.0, 0.012, math.Min(sm, 1-sm))
		k := (0.44 + 0.07*pr + 0.05*(br-0.5)) * (0.7 + 0.3*seam)
		return texel{k * (1 + 0.22*ru), k * (1 - 0.12*ru), k * (1 - 0.42*ru), pr*0.7 + 0.1*br + 0.2*seam, 0.4 + 0.5*ru}
	default: // Dach: Kies und Bitumenbahnen
		gr := tnoise(u, v, 200, 81)
		gr2 := tnoise(u, v, 90, 82)
		big := pfbm(u, v, 5, 4, 83)
		s := math.Mod(u*5, 1)
		seam := smoothstepF(0.004, 0.018, math.Min(s, 1-s))
		pud := smoothstepF(0.62, 0.68, big)
		k := (0.42 + 0.14*(gr-0.5) + 0.08*(gr2-0.5) + 0.16*(big-0.5)) * (0.75 + 0.25*seam) * (1 - 0.2*pud)
		return texel{k * 1.01, k, k * 0.98, 0.5*gr + 0.3*gr2 + 0.2*seam, 0.9 - 0.55*pud}
	}
}

var texBump = [NumTex]float64{2.6, 7.5, 1.8, 1.4, 2.6, 2.2, 2.4, 1.5}

// berechnet beide Bilder einer Lage
func genTexture(t int) (alb, nrm []byte) {
	n := texN
	alb = make([]byte, n*n*4)
	nrm = make([]byte, n*n*4)
	hg := make([]float32, n*n)
	b8 := func(f float64) byte { return byte(clampf(f, 0, 1)*255 + 0.5) }
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			s := texSample(t, float64(x)/float64(n), float64(y)/float64(n))
			i := (y*n + x) * 4
			alb[i], alb[i+1], alb[i+2], alb[i+3] = b8(s.r), b8(s.g), b8(s.b), b8(s.h)
			nrm[i+2] = b8(s.rough)
			nrm[i+3] = 255
			hg[y*n+x] = float32(s.h)
		}
	}
	at := func(x, y int) float64 { return float64(hg[((y+n)%n)*n+(x+n)%n]) }
	k := texBump[t]
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx := (at(x-1, y) - at(x+1, y)) * k
			dy := (at(x, y-1) - at(x, y+1)) * k
			l := math.Sqrt(dx*dx + dy*dy + 1)
			i := (y*n + x) * 4
			nrm[i], nrm[i+1] = b8(dx/l*0.5+0.5), b8(dy/l*0.5+0.5)
		}
	}
	return
}

func (r *Renderer) loadTextures() {
	var al, nr [NumTex][]byte
	var wg sync.WaitGroup
	for t := 0; t < NumTex; t++ {
		wg.Add(1)
		go func(t int) {
			defer wg.Done()
			al[t], nr[t] = genTexture(t)
		}(t)
	}
	wg.Wait()
	up := func(src *[NumTex][]byte) uint32 {
		id := glGenTexture()
		gl("glBindTexture", GL_TEXTURE_2D_ARRAY, uintptr(id))
		gl("glPixelStorei", GL_UNPACK_ALIGNMENT, 4)
		gl("glTexImage3D", GL_TEXTURE_2D_ARRAY, 0, GL_RGBA8, texN, texN, NumTex, 0, GL_RGBA, GL_UNSIGNED_BYTE, 0)
		for t := 0; t < NumTex; t++ {
			gl("glTexSubImage3D", GL_TEXTURE_2D_ARRAY, 0, 0, 0, uintptr(t), texN, texN, 1, GL_RGBA, GL_UNSIGNED_BYTE, ptr(unsafe.Pointer(&src[t][0])))
			runtime.KeepAlive(src[t])
		}
		gl("glGenerateMipmap", GL_TEXTURE_2D_ARRAY)
		gl("glTexParameteri", GL_TEXTURE_2D_ARRAY, GL_TEXTURE_MIN_FILTER, GL_LINEAR_MIPMAP_LINEAR)
		gl("glTexParameteri", GL_TEXTURE_2D_ARRAY, GL_TEXTURE_MAG_FILTER, GL_LINEAR)
		gl("glTexParameteri", GL_TEXTURE_2D_ARRAY, GL_TEXTURE_WRAP_S, GL_REPEAT)
		gl("glTexParameteri", GL_TEXTURE_2D_ARRAY, GL_TEXTURE_WRAP_T, GL_REPEAT)
		// wird die Erweiterung nicht unterstützt, ignoriert der Treiber den Aufruf
		gl("glTexParameteri", GL_TEXTURE_2D_ARRAY, GL_TEXTURE_MAX_ANISOTROPY, 8)
		gl("glGetError")
		return id
	}
	r.texAlb, r.texNrm = up(&al), up(&nr)
}
