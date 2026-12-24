package game

import (
	"hash/fnv"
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
	for id := range enDict {
		_ = id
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
