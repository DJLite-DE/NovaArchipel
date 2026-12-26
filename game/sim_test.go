package game

import (
	"compress/gzip"
	"hash/fnv"
	"io"
	"os"
	"testing"
)

func terrHash(w *World) uint64 {
	h := fnv.New64a()
	h.Write(w.Terr)
	h.Write(w.Deco)
	h.Write(w.Dep)
	return h.Sum64()
}

// Spielstände bis 3.0 müssen exakt dieselbe Karte bekommen wie damals
func TestAlteKarten(t *testing.T) {
	defer func() { MapOpt.Gen = WorldGen }()
	MapOpt = MapOptions{Size: 1, Islands: 9}
	for seed, want := range map[int]uint64{7: oldHash7, 4711: oldHash4711} {
		w, _ := GenWorld(seed)
		if got := terrHash(w); got != want {
			t.Errorf("Seed %d: %d statt %d", seed, got, want)
		}
	}
}

// Jede Karte braucht einen baubaren Startplatz für den Kontor
func TestStartplatz(t *testing.T) {
	for seed := 1; seed <= 60; seed++ {
		MapOpt = MapOptions{Size: []float64{0.85, 1, 1.15}[seed%3], Islands: 9, Gen: WorldGen}
		g := NewGame(seed)
		sh := g.Ships[0]
		ok, coast := false, make([]int, len(g.Islands))
		for y := 0; y < g.W.N; y++ {
			for x := 0; x < g.W.N; x++ {
				if g.CanPlace(BKontor, x, y).OK {
					if dx, dy := float64(x)-sh.X, float64(y)-sh.Y; dx*dx+dy*dy < 200 {
						ok = true
					}
				}
				i := g.W.Idx(x, y)
				if is := g.W.Isl[i]; is >= 0 && g.islandAtFoot(x, y, 3, 3) >= 0 && flach(g.W, x, y) {
					if c, _ := g.coastal(x, y, 3, 3); c {
						coast[is]++
					}
				}
			}
		}
		if !ok {
			t.Errorf("Seed %d: kein Kontor-Platz am Startschiff", seed)
		}
		for i, c := range coast {
			if c < 5 {
				t.Errorf("Seed %d: Insel %d hat nur %d Küstenplätze", seed, i, c)
			}
		}
	}
}

func TestSpeichernLaden(t *testing.T) {
	MapOpt = MapOptions{Size: 1, Islands: 9, Gen: WorldGen}
	g := BuildDemo(7, 3)
	g.BuildMoonDemo()
	g.follow("Siegerehrung", 50)
	b, err := g.saveBytes()
	if err != nil {
		t.Fatal(err)
	}
	l, err := loadBytes(b)
	if err != nil {
		t.Fatal(err)
	}
	if terrHash(l.W) == 0 || len(l.B) != len(g.B) || l.Other == nil || l.NextEv != "Siegerehrung" || l.Map.Gen != WorldGen {
		t.Fatal("Spielstand unvollständig")
	}
	for i := 0; i < 2400; i++ {
		l.step(0.5)
	}
	if l.Event0 == nil && len(l.Log) == 0 {
		t.Fatal("keine Ereignisse")
	}
}

// Jede Entscheidung jedes Ereignisses einmal auslösen, auch auf dem Mond
func TestEreignisse(t *testing.T) {
	g := BuildDemo(7, 2)
	g.BuildMoonDemo()
	for _, moon := range []bool{false, true} {
		if moon {
			g.SwitchRegion()
		}
		for _, e := range append(append([]GameEvent(nil), gameEvents...), chainEvents...) {
			for k := range e.Choices {
				g.Credits = 50000
				g.startEvent(e)
				g.chooseEvent(k)
				g.step(0.25)
			}
			if last := e.Choices[len(e.Choices)-1]; last.OK != nil {
				t.Errorf("%s: letzte Wahl muss immer möglich sein", e.Title)
			}
			if g.NextEv != "" {
				found := false
				for _, c := range chainEvents {
					found = found || c.Title == g.NextEv
				}
				if !found {
					t.Errorf("Folgeereignis %q fehlt", g.NextEv)
				}
			}
		}
	}
	need := []string{}
	for _, b := range BTypes {
		need = append(need, b.Name, b.Desc)
	}
	for _, x := range Goods {
		need = append(need, x.Name)
	}
	for _, x := range Techs {
		need = append(need, x.Name, x.Desc)
	}
	for _, x := range Quests {
		need = append(need, x.Title, x.Desc)
	}
	for _, x := range Achievements {
		need = append(need, x.Name, x.Desc)
	}
	for _, x := range Tiers {
		need = append(need, x.Name, x.Plural)
	}
	for _, x := range need {
		if _, ok := enDict[x]; !ok {
			t.Errorf("Übersetzung fehlt: %s", x)
		}
	}
	for _, e := range append(append([]GameEvent(nil), gameEvents...), chainEvents...) {
		for _, s := range append([]string{e.Title, e.Text}, e.Choices[0].Label, e.Choices[1].Label) {
			if _, ok := enDict[s]; !ok {
				t.Errorf("Übersetzung fehlt: %s", s)
			}
		}
	}
}

// Referenzwerte aus Version 3.0
const (
	oldHash7    uint64 = 13671550518439858586
	oldHash4711 uint64 = 17266068974162423602
)

func flach(w *World, x, y int) bool {
	for yy := y; yy < y+3; yy++ {
		for xx := x; xx < x+3; xx++ {
			if tt := w.Terr[w.Idx(xx, yy)]; tt != TSand && tt != TGrass {
				return false
			}
		}
	}
	return true
}

func TestNachbarschaft(t *testing.T) {
	MapOpt = MapOptions{Size: 1, Islands: 9, Gen: WorldGen}
	g := BuildDemo(7, 3)
	var h *Building
	for _, b := range g.B {
		if b.T == BHouse {
			h = b
			break
		}
	}
	base := len(g.areaFactors(BHouse, h.X, h.Y, h.Isl, h.ID))
	_ = base
	s0 := 0.0
	for _, f := range g.areaFactors(BHouse, h.X, h.Y, h.Isl, h.ID) {
		s0 += f.V
	}
	// Stahlwerk nebenan verschlechtert, Theater verbessert
	g.B = append(g.B, &Building{ID: 99999, T: BTheater, X: h.X + 3, Y: h.Y, Isl: h.Isl})
	s1 := 0.0
	for _, f := range g.areaFactors(BHouse, h.X, h.Y, h.Isl, h.ID) {
		s1 += f.V
	}
	if s1-s0 != 8 {
		t.Errorf("Theater: %v statt 8", s1-s0)
	}
	g.B = append(g.B, &Building{ID: 99998, T: BStahl, X: h.X - 4, Y: h.Y, Isl: h.Isl})
	s2 := 0.0
	for _, f := range g.areaFactors(BHouse, h.X, h.Y, h.Isl, h.ID) {
		s2 += f.V
	}
	if s2 >= s1 {
		t.Errorf("Stahlwerk stört nicht: %v → %v", s1, s2)
	}
}

func TestAuswahl(t *testing.T) {
	tier := &Tiers[TTechniker] // 2 Pflicht, 3 von 4
	if _, _, ok := houseScore(tier, []float64{1, 1, 1, 0, 1, 1}); !ok {
		t.Error("eine Auswahl darf fehlen")
	}
	if _, _, ok := houseScore(tier, []float64{1, 0, 1, 1, 1, 1}); ok {
		t.Error("Pflicht darf nicht fehlen")
	}
	if sc, ex, _ := houseScore(tier, []float64{1, 1, 1, 1, 1, 1}); sc != 1 || ex != 1 {
		t.Errorf("alles erfüllt: %v %v", sc, ex)
	}
	for i := range Tiers {
		if Tiers[i].Basic+Tiers[i].Want > len(Tiers[i].Needs) {
			t.Errorf("Stufe %d verlangt zu viel", i)
		}
	}
}

func TestVisionaere(t *testing.T) {
	MapOpt = MapOptions{Size: 1, Islands: 9, Gen: WorldGen}
	g := BuildDemo(7, 3)
	pop0, bal0 := g.Pop, g.Balance
	g.DemoVisionaries(25)
	q, w := map[int]int{}, map[int]int{}
	for _, b := range g.B {
		if b.T == BHouse {
			q[int(b.Qual)/5*5]++
		} else if BTypes[b.T].Out >= 0 {
			w[int(b.workMul()*100+0.5)]++
		}
	}
	t.Logf("vorher %v %.0f/min, nachher %v %.0f/min, Qualität %v, Standort %v, Fin %+v", pop0, bal0, g.Pop, g.Balance, q, w, g.Fin)
	if g.Pop[TVisionaere] == 0 {
		t.Error("keine Visionäre eingezogen")
	}
	// Abwahl spart Ware
	g.NoServe[TVisionaere][GAndroid] = true
	_, c := g.goodRates()
	if c[GAndroid] != 0 {
		t.Error("abgewählte Ware wird weiter verbraucht")
	}
	b, _ := g.saveBytes()
	l, err := loadBytes(b)
	if err != nil || !l.NoServe[TVisionaere][GAndroid] || l.Pop[TVisionaere]+l.MaxPop[TVisionaere] == 0 {
		t.Error("Spielstand verliert Visionäre", err)
	}
}

func TestForschungsbaum(t *testing.T) {
	seen := map[[3]int]string{}
	for i, tc := range Techs {
		k := [3]int{tc.Br, tc.X, tc.Y}
		if seen[k] != "" || tc.Name == "" || tc.X > 3 || tc.Y > 2 {
			t.Errorf("%s: Platz %v doppelt oder falsch (%s)", tc.Name, k, seen[k])
		}
		seen[k] = tc.Name
		if tc.Req >= 0 && Techs[tc.Req].Br == tc.Br && Techs[tc.Req].X >= tc.X {
			t.Errorf("%s steht nicht rechts von %s", tc.Name, Techs[tc.Req].Name)
		}
		// keine Kreise
		n := 0
		for r := tc.Req; r >= 0; r = Techs[r].Req {
			if n++; n > NumTechs {
				t.Fatalf("Kreis bei Technologie %d", i)
			}
		}
	}
}

// Ein echter Spielstand aus Version 3.1 muss sich laden und weiterspielen lassen
func TestSpielstand31(t *testing.T) {
	f, err := os.Open("testdata/spielstand31.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	z, _ := gzip.NewReader(f)
	data, _ := io.ReadAll(z)
	g, err := loadBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	if !g.Tech[TechNetz] || g.Other == nil || len(g.B) < 50 {
		t.Fatal("Spielstand unvollständig")
	}
	g.step(0.25)
	p0, b0 := g.Pop, g.Balance
	for i := 0; i < 4800; i++ {
		g.step(0.25)
	}
	t.Logf("nach dem Laden %v %.0f/min, nach 20 min %v %.0f/min, Guthaben %.0f", p0, b0, g.Pop, g.Balance, g.Credits)
	if g.totalPop() < (p0[0]+p0[1]+p0[2])/2 {
		t.Error("Bevölkerung bricht ein")
	}
}

// Spielanfang: schlechte Lage darf den Aufstieg zu Technikern und Ingenieuren nicht verhindern
func TestAufstiegNebenFabrik(t *testing.T) {
	for i := TTechniker; i <= TIngenieure; i++ {
		if !qualOK(&Tiers[i], qualMin) {
			t.Errorf("%s verlangen Wohnqualität", Tiers[i].Plural)
		}
	}
	if qualOK(&Tiers[TVisionaere], 0) {
		t.Error("Visionäre müssen Wohnqualität verlangen")
	}
	MapOpt = MapOptions{Size: 1, Islands: 9, Gen: WorldGen}
	g := BuildDemo(7, 3)
	n := 0
	for _, b := range g.B {
		if b.T == BHouse && b.Tier >= TTechniker && b.Qual < 0 {
			n++
		}
	}
	if n == 0 {
		t.Error("kein Haus in schlechter Lage ist aufgestiegen")
	}
	g2 := BuildDemo(7, 1)
	t.Logf("Phase 1: %v %.0f/min, Phase 3: %v %.0f/min", g2.Pop, g2.Balance, g.Pop, g.Balance)
}
