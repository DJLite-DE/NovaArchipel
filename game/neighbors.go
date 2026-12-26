package game

import (
	"math"
	"sort"
)

// ================================================================ Nachbarschaft
//
// Gebäude wirken auf ihre Umgebung: Häuser bekommen Wohnqualität (mehr oder weniger
// Steuern), Betriebe einen Standortfaktor (mehr oder weniger Produktion).

type AreaFx struct {
	Home  float64 // Wohnqualität je Gebäude
	R     float64 // Reichweite in Kacheln
	Stack int     // so viele Gebäude derselben Art zählen
}

var areaFx [NumBTypes]AreaFx

func init() {
	set := func(t int, home, r float64, stack int) { areaFx[t] = AreaFx{home, r, stack} }
	set(BPark, 3, 4, 5)
	set(BKomm, 4, 7, 1)
	set(BMedi, 3, 8, 1)
	set(BLabor, 3, 8, 1)
	set(BTheater, 8, 9, 1)
	set(BFeuer, 2, 8, 1)
	set(BRoest, 3, 4, 1) // Kaffeeduft
	set(BGourmet, 3, 5, 1)
	set(BSchrott, -5, 5, 2)
	set(BRecycle, -7, 5, 2)
	set(BNahrung, -2, 4, 2)
	set(BStahl, -10, 7, 2)
	set(BErz, -5, 6, 2)
	set(BSilMine, -5, 6, 2)
	set(BTextil, -3, 4, 2)
	set(BChip, -3, 4, 2)
	set(BRobot, -4, 5, 2)
	set(BWind, -2, 3, 3)
	set(BFusion, -8, 7, 1)
	set(BWerft, -4, 5, 1)
	set(BTurret, -2, 3, 2)
	set(BRaumhafen, -12, 9, 1)
}

const (
	qualMin, qualMax = -20, 25
	workMin, workMax = 0.8, 1.35
	chainR           = 6.0
	storeR           = 5.0
	labR             = 10.0
	dirtR            = 5.0
)

// Factor ist ein einzelner Einfluss für die Anzeige
type Factor struct {
	T int     // Gebäudetyp, der wirkt
	N int     // Anzahl
	V float64 // Punkte (Häuser) oder Prozent (Betriebe)
}

func isFood(t int) bool {
	return t == BNahrung || t == BGourmet || t == BWasser || t == BAlgen
}

func isDirty(t int) bool {
	return t == BSchrott || t == BRecycle || t == BStahl || t == BErz || t == BSilMine || t == BFusion || t == BRobot
}

func (g *Game) negMul() float64 {
	if g.HasTech(TechFilter) {
		return 0.5
	}
	return 1
}

// Einflüsse auf ein Gebäude vom Typ t an Position (x,y); skip = eigene ID
func (g *Game) areaFactors(t, x, y, isl, skip int) []Factor {
	bt := &BTypes[t]
	cx, cy := float64(x)+float64(bt.W)/2, float64(y)+float64(bt.H)/2
	var cnt [NumBTypes]int
	home := t == BHouse
	if !home && bt.Out < 0 {
		return nil
	}
	for _, o := range g.B {
		if o.ID == skip || o.Paused || o.Isl != isl {
			continue
		}
		var r float64
		switch {
		case home:
			r = areaFx[o.T].R
		case o.T == BLager || o.T == BKontor:
			r = storeR
		case o.T == BLabor:
			r = labR
		case isFood(t) && isDirty(o.T):
			r = dirtR
		case BTypes[o.T].Out >= 0:
			r = chainR
		}
		if r == 0 {
			continue
		}
		ox, oy := o.Center()
		if math.Hypot(ox-cx, oy-cy) <= r {
			cnt[o.T]++
		}
	}
	var fs []Factor
	add := func(o, n int, v float64) {
		if v < 0 {
			v *= g.negMul()
		} else if !home && g.HasTech(TechLogistik) {
			v *= 1.5
		}
		fs = append(fs, Factor{o, n, v})
	}
	for o, n := range cnt {
		if n == 0 {
			continue
		}
		if home {
			f := areaFx[o]
			n = imin(n, f.Stack)
			v := f.Home * float64(n)
			if o == BPark && g.HasTech(TechGarten) {
				v *= 2
			}
			add(o, n, v)
			continue
		}
		switch {
		case o == BLager || o == BKontor:
			if cnt[BLager] > 0 && o == BKontor {
				continue // Lager in der Nähe zählt nur einmal
			}
			add(o, 1, 5)
		case o == BLabor:
			if bt.Cat == CatT3 {
				add(o, 1, 10)
			}
		case isFood(t) && isDirty(o):
			add(o, imin(n, 2), -8*float64(imin(n, 2)))
		default:
			// kurze Wege: Zulieferer oder Abnehmer in der Nähe
			if chained(t, o) {
				add(o, 1, 10)
			}
		}
	}
	sort.SliceStable(fs, func(i, j int) bool { return math.Abs(fs[i].V) > math.Abs(fs[j].V) })
	return fs
}

// liefert a an b oder b an a?
func chained(a, b int) bool {
	for _, in := range BTypes[a].In {
		if BTypes[b].Out == in {
			return true
		}
	}
	for _, in := range BTypes[b].In {
		if BTypes[a].Out == in {
			return true
		}
	}
	return false
}

func sumFactors(t int, fs []Factor) float64 {
	s := 0.0
	for _, f := range fs {
		s += f.V
	}
	if t == BHouse {
		return clampf(s, qualMin, qualMax)
	}
	return clampf(s, (workMin-1)*100, (workMax-1)*100)
}

func (g *Game) updateNeighbors() {
	for _, b := range g.B {
		if b.T != BHouse && BTypes[b.T].Out < 0 {
			continue
		}
		s := sumFactors(b.T, g.areaFactors(b.T, b.X, b.Y, b.Isl, b.ID))
		if b.T == BHouse {
			b.Qual = s
		} else {
			b.Work = 1 + s/100
		}
	}
}

func (b *Building) workMul() float64 {
	if b.Work == 0 {
		return 1
	}
	return b.Work
}

// Wirkung eines geplanten Gebäudes auf bestehende Häuser: Anzahl und Punkte je Haus
func (g *Game) homesAffected(t, x, y, isl int) (n int, v float64) {
	f := areaFx[t]
	if f.R == 0 {
		return 0, 0
	}
	cx, cy := float64(x)+float64(BTypes[t].W)/2, float64(y)+float64(BTypes[t].H)/2
	for _, h := range g.B {
		if h.T != BHouse || h.Isl != isl {
			continue
		}
		hx, hy := h.Center()
		if math.Hypot(hx-cx, hy-cy) <= f.R {
			n++
		}
	}
	v = f.Home
	if v < 0 {
		v *= g.negMul()
	} else if t == BPark && g.HasTech(TechGarten) {
		v *= 2
	}
	return
}

func qualCol(v float64) RGB {
	switch {
	case v > 0:
		return cGreen
	case v < 0:
		return cRed
	}
	return cDim
}

func factorLine(f Factor, home bool) string {
	n := T(BTypes[f.T].Name)
	if f.N > 1 {
		n = itoa(f.N) + "× " + n
	}
	if home {
		return Tf("%+.0f  %s", f.V, n)
	}
	return Tf("%+.0f %%  %s", f.V, n)
}

// Hinweis am Mauszeiger beim Platzieren
func (g *Game) placeHint(t, x, y int) (lines []string, cols []RGB) {
	bt := &BTypes[t]
	isl := g.islandAtFoot(x, y, bt.W, bt.H)
	if isl < 0 {
		return
	}
	if t == BHouse || bt.Out >= 0 {
		fs := g.areaFactors(t, x, y, isl, -1)
		s := sumFactors(t, fs)
		if t == BHouse {
			lines = append(lines, Tf("Wohnqualität %+.0f", s))
		} else {
			lines = append(lines, Tf("Standort %+.0f %%", s))
		}
		cols = append(cols, qualCol(s))
		for i, f := range fs {
			if i == 4 {
				break
			}
			lines = append(lines, factorLine(f, t == BHouse))
			cols = append(cols, qualCol(f.V).Mix(cDim, 0.5))
		}
	}
	if n, v := g.homesAffected(t, x, y, isl); n > 0 {
		lines = append(lines, Tf("Häuser in der Nähe: %d (je %+.0f)", n, v))
		cols = append(cols, qualCol(v))
	}
	return
}

// ================================================================ Bedürfnisse mit Auswahl

// Bewertung eines Hauses: Pflichtbedürfnisse zählen alle, von den übrigen genügt eine Auswahl
func houseScore(tier *TierInfo, ful []float64) (score float64, extra int, ready bool) {
	ready = true
	base := 0.0
	var opt []float64
	for k, f := range ful {
		if k < tier.Basic {
			base += f
			if f < 0.9 {
				ready = false
			}
		} else {
			opt = append(opt, f)
		}
	}
	sort.Sort(sort.Reverse(sort.Float64Slice(opt)))
	got := 0.0
	for i, f := range opt {
		if i < tier.Want {
			got += f
			if f < 0.9 {
				ready = false
			}
		} else if f >= 0.9 {
			extra++
		}
	}
	score = (base + got) / float64(tier.Basic+tier.Want)
	return
}

// Steuerbonus je zusätzlich erfülltem Bedürfnis
func (g *Game) extraBonus() float64 {
	if g.HasTech(TechFest) {
		return 0.10
	}
	return 0.05
}

func (g *Game) serves(tier, good int) bool {
	return good < 0 || !g.NoServe[tier][good]
}

func (g *Game) serviceR(t int) float64 {
	r := float64(BTypes[t].Radius)
	if g.HasTech(TechDienste) {
		r *= 1.2
	}
	return r
}

func isService(t int) bool { return t == BKomm || t == BMedi || t == BLabor || t == BTheater }

// Nur Stufen mit eigener Vorgabe (Visionäre) verlangen Wohnqualität – alle anderen
// ziehen auch neben Fabriken ein, zahlen dort aber weniger.
func qualOK(next *TierInfo, q float64) bool { return next.MinQual <= 0 || q >= next.MinQual }

// voraussichtliche Steuern eines Hauses pro Minute
func (g *Game) houseTax(b *Building) float64 {
	tier := &Tiers[b.Tier]
	sc, ex := 0.0, 0
	if len(b.Fulfil) == len(tier.Needs) {
		sc, ex, _ = houseScore(tier, b.Fulfil)
	}
	return b.Res * tier.Tax * (0.5 + 0.5*sc) * (1 + g.extraBonus()*float64(ex)) * (1 + b.Qual/100) * g.taxMul()
}
