package game

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// ================================================================ Forschung

type Tech struct {
	Name string
	Desc string
	Cost int
	Req  int // vorausgesetzte Technologie (-1 keine)
	Br   int // Zweig
	X, Y int // Platz im Baum
}

const (
	TechFertigung = iota
	TechLager
	TechSteuern
	TechFrachter
	TechSozial
	TechEnergie
	TechBrand
	TechLaser
	TechRaketen
	TechAutomation
	TechHandel
	TechMetropole
	TechModulbau
	TechKreislauf
	TechNetz
	TechTourismus
	TechLogistik
	TechBergbau
	TechAgrar
	TechPreise
	TechGarten
	TechDienste
	TechBildung
	TechFest
	TechFilter
	TechSpeicher
	TechRumpf
	TechWind
	NumTechs
)

var Techs = [NumTechs]Tech{
	{"Effiziente Fertigung", "+10 % Produktion in allen Betrieben", 20, -1, 0, 0, 0},
	{"Kompaktlager", "+25 Lagerkapazität je Kontor und Lagerhaus", 25, -1, 0, 0, 1},
	{"Steuerreform", "+10 % Steuereinnahmen", 35, -1, 1, 0, 0},
	{"Leichtbau-Frachter", "Schiffe fahren 25 % schneller", 40, TechLager, 0, 1, 1},
	{"Sozialprogramme", "-10 % Unterhaltskosten", 45, TechSteuern, 1, 1, 0},
	{"Fusionsoptimierung", "+15 % Energie aus allen Kraftwerken", 55, TechFertigung, 2, 1, 0},
	{"Brandschutz-Drohnen", "Brandgefahr halbiert", 50, TechSozial, 2, 0, 1},
	{"Laserabwehr II", "+40 % Schaden für Korvetten und Abwehrtürme", 70, TechEnergie, 2, 2, 1},
	{"Raketentechnik", "Raketen zum Mond starten alle 60 s statt 90 s", 80, TechFrachter, 2, 2, 2},
	{"Vollautomation", "weitere +15 % Produktion", 110, TechEnergie, 0, 3, 0},
	{"Interstellarer Handel", "+50 % Einnahmen aus Handelsabkommen", 90, TechSteuern, 0, 3, 1},
	{"Metropolenplanung", "+15 % Steuern und Bürger steigen schneller auf", 150, TechAutomation, 1, 3, 0},
	{"Modulbauweise", "Gebäude sind 40 % schneller fertig", 30, -1, 0, 0, 2},
	{"Ressourcenkreislauf", "Bewohner verbrauchen 15 % weniger Waren", 65, TechSozial, 1, 2, 0},
	{"Forschungsnetzwerk", "+30 % Forschungspunkte", 45, TechModulbau, 1, 1, 2},
	{"Archipel-Tourismus", "+45 Credits/min je Kolonie", 85, TechNetz, 1, 3, 2},
	{"Kurze Wege", "Vorteile guter Standorte wirken 50 % stärker", 60, TechModulbau, 0, 1, 2},
	{"Tiefenbohrung", "Minen und Schrottsammler fördern 20 % mehr", 70, TechAgrar, 0, 2, 0},
	{"Präzisionsanbau", "Algenfarmen und Plantagen liefern 20 % mehr", 40, TechFertigung, 0, 1, 0},
	{"Handelsbörse", "Die Orion-Gilde zahlt 15 % mehr für deine Waren", 75, TechFrachter, 0, 2, 1},
	{"Vertikale Gärten", "Grünanlagen bringen doppelte Wohnqualität", 40, -1, 1, 0, 1},
	{"Bürgernetz", "Dienstgebäude erreichen 20 % mehr Umkreis", 60, TechGarten, 1, 1, 1},
	{"Bildungsoffensive", "Labore liefern 50 % mehr Forschungspunkte", 80, TechNetz, 1, 2, 2},
	{"Festkultur", "Zusätzlich erfüllte Bedürfnisse bringen doppelten Steuerbonus", 95, TechDienste, 1, 2, 1},
	{"Abgasfilter", "Fabriken stören ihre Umgebung nur noch halb so stark", 90, TechEnergie, 2, 2, 0},
	{"Netzspeicher", "Stromausfälle dauern nur noch 15 statt 40 Sekunden", 45, TechWind, 2, 1, 1},
	{"Verbundpanzerung", "Korvetten nehmen 30 % weniger Schaden", 100, TechLaser, 2, 3, 1},
	{"Leichtlaufrotoren", "Windturbinen liefern 50 % mehr Energie", 30, -1, 2, 0, 0},
}

func (g *Game) HasTech(t int) bool { return t >= 0 && t < NumTechs && g.Tech[t] }

// Bonus je Gebäudeart durch Forschung
func (g *Game) typeMul(t int) float64 {
	switch t {
	case BErz, BSilMine, BHe3, BSchrott:
		if g.HasTech(TechBergbau) {
			return 1.2
		}
	case BAlgen, BKaffeePl, BFaserPl:
		if g.HasTech(TechAgrar) {
			return 1.2
		}
	}
	return 1
}

// Anteil des Grundpreises beim Verkauf an die Gilde
func (g *Game) sellMul() float64 {
	if g.HasTech(TechPreise) {
		return 0.805
	}
	return 0.7
}

func (g *Game) prodMul() float64 {
	m := 1.0
	if g.HasTech(TechFertigung) {
		m += 0.10
	}
	if g.HasTech(TechAutomation) {
		m += 0.15
	}
	if g.Buff > 0 {
		m *= g.BuffMul
	}
	if g.Credits < 0 {
		m *= 0.7 // Schulden: Zulieferer arbeiten nur noch auf Sparflamme
	}
	return m
}

// Forschungspunkte pro Minute
func (g *Game) researchRate() float64 {
	r := 0.4 + float64(g.Pop[1])/120 + float64(g.Pop[2])/50 + float64(g.Pop[3])/35
	for _, b := range g.allBuildingsAllRegions() {
		if b.Own == 0 && b.T == BLabor && b.Constr == 0 && b.Status == StOK {
			r += 2
			if g.HasTech(TechBildung) {
				r++
			}
		}
	}
	if g.HasTech(TechNetz) {
		r *= 1.3
	}
	return r
}

func (g *Game) allBuildingsAllRegions() []*Building {
	if g.Other == nil {
		return g.B
	}
	return append(append([]*Building(nil), g.B...), g.Other.B...)
}

func (g *Game) Research(t int) bool {
	tc := &Techs[t]
	if g.Tech[t] || (tc.Req >= 0 && !g.Tech[tc.Req]) || g.RP < float64(tc.Cost) {
		return false
	}
	g.RP -= float64(tc.Cost)
	g.Tech[t] = true
	g.Notify(T("Erforscht: ")+T(tc.Name)+" – "+tc.Desc, hex(0x7ad0ff))
	PlaySfx(SfxQuest)
	g.dirty = true
	return true
}

func (g *Game) drawResearch(c *Canvas) {
	u := g.UI
	c.FillRect(0, 0, c.W, c.H, RGB{2, 6, 12}, 185)
	pw, ph := imin(1060, c.W-40), imin(640, c.H-30)
	px, py := c.W/2-pw/2, c.H/2-ph/2
	u.panel(c, px, py, pw, ph)
	c.Text(FSmall, px+24, py+16, "ZUKUNFTSTECHNOLOGIEN", cAccent)
	c.Text(FBig, px+24, py+34, "Forschung", cText)
	c.TextR(FBold, px+pw-150, py+26, Tf("%d Forschungspunkte", int(g.RP)), hex(0x7ad0ff))
	c.TextR(FSmall, px+pw-150, py+50, Tf("+%.1f pro Minute (Labore, Techniker, Ingenieure)", g.researchRate()), cDim)
	if u.button(c, px+pw-130, py+20, 110, 34, "Schließen", true) || In.KeyHit[KEsc] {
		u.ShowResearch = false
		In.KeyHit[KEsc] = false
	}
	// Zweige als Reiter
	tx := px + 24
	for i, n := range TechBranches {
		done, all := 0, 0
		for t := range Techs {
			if Techs[t].Br == i {
				all++
				if g.Tech[t] {
					done++
				}
			}
		}
		lab := T(n) + Tf("  %d/%d", done, all)
		tw := TextW(FNormal, lab) + 36
		if u.button(c, tx, py+76, tw, 32, lab, true) {
			u.TechTab = i
		}
		if u.TechTab == i {
			c.FillRect(tx+8, py+109, tw-16, 3, cAccent, 255)
		}
		tx += tw + 10
	}
	const cols, rows = 4, 3
	gapX, gapY := 34, 14
	cw := (pw - 48 - (cols-1)*gapX) / cols
	chh := (ph-126-20)/rows - gapY
	at := func(t int) (int, int) {
		return px + 24 + Techs[t].X*(cw+gapX), py + 126 + Techs[t].Y*(chh+gapY)
	}
	// Verbindungslinien
	for t := range Techs {
		tc := &Techs[t]
		if tc.Br != u.TechTab || tc.Req < 0 || Techs[tc.Req].Br != tc.Br {
			continue
		}
		x0, y0 := at(tc.Req)
		x1, y1 := at(t)
		col := RGB{60, 76, 100}
		if g.Tech[tc.Req] {
			col = cAccent
		}
		x0 += cw
		y0 += chh / 2
		y1 += chh / 2
		mx := x1 - gapX/2
		c.FillRect(x0, y0-1, mx-x0+1, 3, col, 220)
		c.FillRect(mx, imin(y0, y1)-1, 3, imax(y0, y1)-imin(y0, y1)+3, col, 220)
		c.FillRect(mx, y1-1, x1-mx, 3, col, 220)
	}
	for t := 0; t < NumTechs; t++ {
		tc := &Techs[t]
		if tc.Br != u.TechTab {
			continue
		}
		x, y := at(t)
		done := g.Tech[t]
		avail := tc.Req < 0 || g.Tech[tc.Req]
		bg := RGB{14, 22, 36}
		if done {
			bg = RGB{14, 48, 44}
		} else if !avail {
			bg = RGB{18, 20, 26}
		}
		c.RoundRect(x, y, cw, chh, 10, bg, 245)
		col := cText
		if !avail && !done {
			col = RGB{110, 120, 135}
		}
		c.Text(FBold, x+14, y+10, tc.Name, col)
		for i, l := range WrapText(FSmall, tc.Desc, cw-26) {
			c.Text(FSmall, x+14, y+36+i*17, l, cDim)
		}
		switch {
		case done:
			c.Text(FBold, x+14, y+chh-32, "Erforscht", cGreen)
		case !avail:
			c.Text(FSmall, x+14, y+chh-28, T("Benötigt: ")+T(Techs[tc.Req].Name), RGB{190, 150, 120})
		default:
			if u.button(c, x+14, y+chh-42, cw-28, 32, Tf("Erforschen (%d FP)", tc.Cost), g.RP >= float64(tc.Cost)) {
				g.Research(t)
			}
		}
	}
}

var TechBranches = []string{"Wirtschaft", "Gesellschaft", "Technik & Verteidigung"}

// ================================================================ Ereignisse mit Entscheidungen

type EventChoice struct {
	Label string
	Apply func(g *Game)
	OK    func(g *Game) bool
}

type GameEvent struct {
	Title, Text string
	Choices     []EventChoice
}

func payOK(n float64) func(g *Game) bool { return func(g *Game) bool { return g.Credits >= n } }

var gameEvents = []GameEvent{
	{"Wandernde Ingenieurin", "Eine geniale Ingenieurin bietet an, deine Fabriken zu optimieren. Ihr Honorar: 2.500 Credits.", []EventChoice{
		{"Engagieren (+25 % Produktion für 5 Minuten)", func(g *Game) { g.Credits -= 2500; g.setBuff(1.25, 300) }, payOK(2500)},
		{"Ablehnen", func(g *Game) {}, nil}}},
	{"Günstiger Stahl", "Ein Schrotthändler bietet 40 Stahl zum Sonderpreis von 1.200 Credits an.", []EventChoice{
		{"Kaufen", func(g *Game) { g.Credits -= 1200; g.addToKontor(GStahl, 40) }, payOK(1200)},
		{"Kein Interesse", func(g *Game) {}, nil}}},
	{"Streik in den Fabriken", "Die Arbeiter fordern einen Bonus. Ohne Einigung sinkt die Produktion für einige Minuten.", []EventChoice{
		{"Bonus zahlen (2.000 Credits)", func(g *Game) { g.Credits -= 2000 }, payOK(2000)},
		{"Hart bleiben (-40 % Produktion für 3 Minuten)", func(g *Game) { g.setBuff(0.6, 180) }, nil}}},
	{"Meteoritenschauer", "Astronomen warnen vor einem Meteoritenschauer. Ein Schutzschild kostet 3.000 Credits.", []EventChoice{
		{"Schild aktivieren", func(g *Game) { g.Credits -= 3000 }, payOK(3000)},
		{"Risiko eingehen", func(g *Game) {
			if len(g.B) > 0 && g.rng.Float64() < 0.7 {
				g.ignite(g.B[g.rng.Intn(len(g.B))])
			}
		}, nil}}},
	{"Forschungsdurchbruch", "Deine Labore stehen vor einem Durchbruch. Investierst du zusätzliches Geld?", []EventChoice{
		{"Investieren (2.000 Credits, +25 Forschungspunkte)", func(g *Game) { g.Credits -= 2000; g.RP += 25 }, payOK(2000)},
		{"Ergebnisse verkaufen (+3.000 Credits)", func(g *Game) { g.Credits += 3000 }, nil}}},
	{"Stadtfest", "Die Bürger wünschen sich ein großes Fest mit Drohnenshow über dem Hafen.", []EventChoice{
		{"Fest feiern (2.500 Credits, +15 % Steuern für 5 Minuten)", func(g *Game) { g.Credits -= 2500; g.TaxBuff = 300 }, payOK(2500)},
		{"Dieses Jahr nicht", func(g *Game) {}, nil}}},
	{"Treibende Frachtkapsel", "Deine Sensoren orten eine herrenlose Frachtkapsel im Meer.", []EventChoice{
		{"Bergen (+30 Baustoffe, +20 Nahrung)", func(g *Game) { g.addToKontor(GBaustoffe, 30); g.addToKontor(GNahrung, 20) }, nil},
		{"Den Behörden melden (+10 Forschungspunkte)", func(g *Game) { g.RP += 10 }, nil}}},
	{"Investoren von der Erde", "Eine Investorengruppe will in deine Kolonie einsteigen und fordert einen Teil der Einnahmen.", []EventChoice{
		{"Annehmen (+8.000 Credits, -10 % Steuern für 10 Minuten)", func(g *Game) { g.Credits += 8000; g.TaxBuff = -600 }, nil},
		{"Ablehnen", func(g *Game) {}, nil}}},
	{"Unbekanntes Signal", "Ein Langstreckensensor empfängt ein schwaches Signal aus dem offenen Meer.", []EventChoice{
		{"Drohne losschicken (800 Credits)", func(g *Game) { g.Credits -= 800; g.follow("Das Wrack der Elysium", 100) }, payOK(800)},
		{"Ignorieren", func(g *Game) {}, nil}}},
	{"Gleiter-Rennen", "Die Piloten der Inseln möchten ein Rennen rund um das Archipel austragen.", []EventChoice{
		{"Preisgeld stiften (1.500 Credits)", func(g *Game) { g.Credits -= 1500; g.follow("Siegerehrung", 90) }, payOK(1500)},
		{"Zu gefährlich", func(g *Game) {}, nil}}},
	{"Algenblüte", "Warmes Wasser lässt vor der Küste Unmengen an Algen wachsen.", []EventChoice{
		{"Ernten (+40 Algen)", func(g *Game) { g.addToKontor(GAlgen, 40) }, nil},
		{"Erforschen (+12 Forschungspunkte)", func(g *Game) { g.RP += 12 }, nil}}},
	{"Fachkräftemangel", "Den Betrieben fehlen ausgebildete Leute. Ein Ausbildungszentrum würde helfen.", []EventChoice{
		{"Ausbildung fördern (3.500 Credits, +15 % Produktion für 10 Minuten)", func(g *Game) { g.Credits -= 3500; g.setBuff(1.15, 600) }, payOK(3500)},
		{"Abwarten (-10 % Produktion für 5 Minuten)", func(g *Game) { g.setBuff(0.9, 300) }, nil}}},
	{"Softwarefehler im Hafen", "Die Kransteuerung meldet merkwürdige Fehler. Noch läuft alles.", []EventChoice{
		{"Experten rufen (1.200 Credits)", func(g *Game) { g.Credits -= 1200 }, payOK(1200)},
		{"Wird schon gutgehen", func(g *Game) {
			if g.rng.Float64() < 0.6 {
				g.follow("Systemausfall", 120)
			}
		}, nil}}},
	{"Alte Samenbank", "Taucher haben eine versiegelte Samenbank aus dem Jahr 2041 gefunden.", []EventChoice{
		{"Aussäen (+25 Kaffeebohnen, +25 Biofasern)", func(g *Game) { g.addToKontor(GKaffee, 25); g.addToKontor(GFasern, 25) }, nil},
		{"Den Forschern geben (+18 Forschungspunkte)", func(g *Game) { g.RP += 18 }, nil}}},
	{"Sturmflüchtlinge", "Ein Boot mit Familien von einer überfluteten Nachbarinsel bittet um Hilfe.", []EventChoice{
		{"Aufnehmen (-20 Nahrung, -20 Reinwasser, +15 % Steuern für 5 Minuten)", func(g *Game) {
			g.addToKontor(GNahrung, -20)
			g.addToKontor(GWasser, -20)
			g.TaxBuff = 300
		}, func(g *Game) bool { return g.kontorStock(GNahrung) >= 20 && g.kontorStock(GWasser) >= 20 }},
		{"Weiterfahrt bezahlen (600 Credits)", func(g *Game) { g.Credits -= math.Min(600, math.Max(0, g.Credits)) }, nil}}},
	{"Lichtkunst am Hafen", "Eine Künstlerin will die Hafenanlage in ein leuchtendes Kunstwerk verwandeln.", []EventChoice{
		{"Fördern (1.800 Credits)", func(g *Game) { g.Credits -= 1800; g.follow("Ein Besuchermagnet", 150) }, payOK(1800)},
		{"Ablehnen", func(g *Game) {}, nil}}},
}

// Folgeereignisse: treten nur nach einer passenden Entscheidung ein
var chainEvents = []GameEvent{
	{"Das Wrack der Elysium", "Die Drohne hat das Wrack des Forschungsschiffs Elysium gefunden. Für eine Bergung bleibt nur Zeit für eine Sache.", []EventChoice{
		{"Fracht bergen (+25 Stahl, +15 Mikrochips)", func(g *Game) { g.addToKontor(GStahl, 25); g.addToKontor(GChips, 15) }, nil},
		{"Datenspeicher sichern (+40 Forschungspunkte)", func(g *Game) { g.RP += 40 }, nil}}},
	{"Siegerehrung", "Das Rennen war ein voller Erfolg! Tausende wollen die Siegerehrung sehen.", []EventChoice{
		{"Freier Eintritt (+15 % Steuern für 5 Minuten)", func(g *Game) { g.TaxBuff = 300 }, nil},
		{"Tickets verkaufen (+2.600 Credits)", func(g *Game) { g.Credits += 2600 }, nil}}},
	{"Systemausfall", "Der ignorierte Softwarefehler hat die Kransteuerung lahmgelegt.", []EventChoice{
		{"Notfallteam (2.500 Credits)", func(g *Game) { g.Credits -= 2500 }, payOK(2500)},
		{"Aussitzen (-30 % Produktion für 4 Minuten)", func(g *Game) { g.setBuff(0.7, 240) }, nil}}},
	{"Ein Besuchermagnet", "Das Lichtkunstwerk zieht Gäste von allen Inseln an.", []EventChoice{
		{"Abendmarkt eröffnen (+3.500 Credits)", func(g *Game) { g.Credits += 3500 }, nil},
		{"Kunstschule gründen (+25 Forschungspunkte)", func(g *Game) { g.RP += 25 }, nil}}},
}

func (g *Game) setBuff(mul, sec float64) {
	g.BuffMul, g.Buff = mul, sec
}

func (g *Game) addToKontor(gd, n int) {
	for _, I := range g.Islands {
		if I.Owned {
			I.Stock[gd] = math.Max(0, math.Min(float64(I.Cap), I.Stock[gd]+float64(n)))
			return
		}
	}
}

// Bestand der Insel, auf die addToKontor wirkt
func (g *Game) kontorStock(gd int) float64 {
	for _, I := range g.Islands {
		if I.Owned {
			return I.Stock[gd]
		}
	}
	return 0
}

// Folgeereignis vormerken
func (g *Game) follow(title string, sec float64) { g.NextEv, g.NextEvT = title, sec }

const eventTime = 150 // Sekunden Bedenkzeit

func (g *Game) startEvent(e GameEvent) {
	g.Event0, g.Event0T = &e, eventTime
	PlaySfx(SfxNotify)
}

func (g *Game) chooseEvent(k int) {
	e := g.Event0
	if e == nil || k < 0 || k >= len(e.Choices) {
		return
	}
	ch := e.Choices[k]
	if ch.OK != nil && !ch.OK(g) {
		return
	}
	g.Event0 = nil
	// Ereignisse betreffen immer die Erde
	moon := g.Reg == 1
	if moon {
		g.swapRegion()
	}
	ch.Apply(g)
	if moon {
		g.swapRegion()
	}
	g.Notify(T(e.Title)+": "+T(ch.Label), cDim)
}

func (g *Game) updateEvents(dt float64) {
	if g.Buff > 0 {
		g.Buff = math.Max(0, g.Buff-dt)
	}
	if g.TaxBuff > 0 {
		g.TaxBuff = math.Max(0, g.TaxBuff-dt)
	} else if g.TaxBuff < 0 {
		g.TaxBuff = math.Min(0, g.TaxBuff+dt)
	}
	g.RP += g.researchRate() * dt / 60
	if g.Mode == ModeTutorial {
		return
	}
	if g.Event0 != nil {
		// keine Antwort: die letzte Möglichkeit gilt
		g.Event0T -= dt
		if g.Event0T <= 0 {
			g.chooseEvent(len(g.Event0.Choices) - 1)
		}
		return
	}
	if g.NextEv != "" {
		g.NextEvT -= dt
		if g.NextEvT > 0 {
			return
		}
		for _, e := range chainEvents {
			if e.Title == g.NextEv {
				g.startEvent(e)
			}
		}
		g.NextEv = ""
		return
	}
	if g.ownedIslands() == 0 && g.Reg == 0 {
		return
	}
	if g.EvT == 0 {
		g.EvT = 480
	}
	g.EvT -= dt
	if g.EvT <= 0 {
		g.EvT = 420 + g.rng.Float64()*420
		// keines der letzten acht Ereignisse wiederholen
		k := g.rng.Intn(len(gameEvents))
		for contains(g.evSeen, k) {
			k = (k + 1) % len(gameEvents)
		}
		g.evSeen = append(g.evSeen, k)
		if len(g.evSeen) > 8 {
			g.evSeen = g.evSeen[1:]
		}
		g.startEvent(gameEvents[k])
	}
}

func contains(l []int, v int) bool {
	for _, x := range l {
		if x == v {
			return true
		}
	}
	return false
}

func (g *Game) taxMul() float64 {
	m := 1.0
	if g.HasTech(TechSteuern) {
		m += 0.1
	}
	if g.HasTech(TechMetropole) {
		m += 0.15
	}
	if g.TaxBuff > 0 {
		m += 0.15
	} else if g.TaxBuff < 0 {
		m -= 0.10
	}
	return m
}

// Ereigniskarte am linken Rand – das Spiel läuft weiter
func (g *Game) drawEvent(c *Canvas) {
	e := g.Event0
	if e == nil || g.DialogOpen() {
		return
	}
	u := g.UI
	w := 300
	x, y := 12, u.leftY
	lines := WrapText(FSmall, e.Text, w-28)
	split := func(s string) (string, string) {
		s = T(s)
		if i := strings.Index(s, " ("); i > 0 {
			return s[:i], strings.TrimSuffix(s[i+2:], ")")
		}
		return s, ""
	}
	h := 52 + len(lines)*17 + 14
	var subs [][]string
	for _, ch := range e.Choices {
		_, sub := split(ch.Label)
		var sl []string
		if sub != "" {
			sl = WrapText(FSmall, sub, w-48)
		}
		subs = append(subs, sl)
		h += 34 + len(sl)*16 + 6
	}
	u.panel(c, x, y, w, h)
	c.FillRect(x+10, y, w-20, 3, cGold, 255)
	c.Text(FSmall, x+14, y+9, "EREIGNIS", cGold)
	c.TextR(FSmall, x+w-14, y+9, Tf("noch %d:%02d", int(g.Event0T)/60, int(g.Event0T)%60), cDim)
	c.TextS(FBold, x+14, y+25, e.Title, cText)
	yy := y + 50
	for _, l := range lines {
		c.Text(FSmall, x+14, yy, l, RGB{205, 216, 232})
		yy += 17
	}
	yy += 6
	for k, ch := range e.Choices {
		ok := ch.OK == nil || ch.OK(g)
		head, _ := split(ch.Label)
		bh := 34 + len(subs[k])*16
		if u.button(c, x+12, yy, w-24, bh, "", ok) {
			g.chooseEvent(k)
			u.leftY += h + 10
			return
		}
		col := cText
		if !ok {
			col = RGB{110, 120, 135}
		}
		c.Text(FNormal, x+24, yy+6, head, col)
		for i, l := range subs[k] {
			c.Text(FSmall, x+24, yy+28+i*16, l, cDim)
		}
		yy += bh + 6
	}
	bar(c, x+12, y+h-10, w-24, 4, g.Event0T/eventTime, cGold)
	u.leftY = y + h + 10
}

// ---------------------------------------------------------------- Meldungen am Rand + Protokoll

type LogEntry struct {
	Text string
	Col  RGB
	Day  int
	Hour float64
}

func (g *Game) drawNotifs(c *Canvas) {
	u := g.UI
	x := 12
	bottom := c.H - (62 + (NumGoods+1)/2*26 + 4) - 12 - 10
	if g.currentIsland() == nil {
		bottom = c.H - 20
	}
	// Protokoll-Schalter
	bw := 118
	by := bottom - 26
	if by < u.leftY {
		return
	}
	if u.button(c, x, by, bw, 24, "", true) {
		u.ShowLog = !u.ShowLog
	}
	c.Text(FSmall, x+10, by+4, Tf("Meldungen (%d)", len(g.Log)), cDim)
	u.panels = append(u.panels, [4]int{x, by, bw, 24})
	if u.ShowLog {
		w, h := 420, imin(330, by-u.leftY-8)
		if h < 90 {
			h = 90
		}
		ly := by - h - 6
		u.panel(c, x, ly, w, h)
		yy := ly + h - 26
		for i := len(g.Log) - 1; i >= 0 && yy > ly+6; i-- {
			e := g.Log[i]
			ls := WrapText(FSmall, e.Text, w-120)
			yy -= (len(ls) - 1) * 16
			if yy < ly+6 {
				break
			}
			c.Text(FSmall, x+12, yy, Tf("Tag %d %02d:%02d", e.Day+1, int(e.Hour), int(e.Hour*60)%60), RGB{120, 135, 155})
			for k, l := range ls {
				c.Text(FSmall, x+104, yy+k*16, l, e.Col)
			}
			yy -= 21
		}
		return
	}
	// die neuesten Meldungen darüber
	yy := by - 6
	for i := len(g.Notifs) - 1; i >= 0; i-- {
		n := g.Notifs[i]
		a := int(clampf(n.T, 0, 1) * 255)
		ls := WrapText(FSmall, n.Text, 330)
		hh := len(ls)*17 + 9
		yy -= hh
		if yy < u.leftY {
			break
		}
		w := 0
		for _, l := range ls {
			w = imax(w, TextW(FSmall, l))
		}
		c.RoundRect(x, yy, w+26, hh, 6, RGB{8, 13, 22}, a*205/255)
		c.FillRect(x, yy+3, 3, hh-6, n.Col, a)
		for k, l := range ls {
			c.TextA(FSmall, x+13, yy+4+k*17, l, n.Col, a)
		}
		yy -= 4
	}
}

// ================================================================ Erfolge

type Achievement struct {
	ID, Name, Desc string
	Check          func(g *Game) bool
}

var Achievements = []Achievement{
	{"kontor", "Erster Spatenstich", "Gründe deinen ersten Kontor", func(g *Game) bool { return countB(g, BKontor) > 0 }},
	{"pop100", "Kleine Gemeinde", "Erreiche 100 Einwohner", func(g *Game) bool { return g.totalPop() >= 100 }},
	{"pop1000", "Großstadt", "Erreiche 1.000 Einwohner", func(g *Game) bool { return g.totalPop() >= 1000 }},
	{"pop5000", "Megacity", "Erreiche 5.000 Einwohner", func(g *Game) bool { return g.totalPop() >= 5000 }},
	{"tech", "Fachkräfte", "Die ersten Techniker ziehen ein", func(g *Game) bool { return g.MaxPop[TTechniker] > 0 }},
	{"ing", "Ingenieurskunst", "Die ersten Ingenieure ziehen ein", func(g *Game) bool { return g.MaxPop[TIngenieure] > 0 }},
	{"ing500", "Denkfabrik", "500 Ingenieure", func(g *Game) bool { return g.MaxPop[TIngenieure] >= 500 }},
	{"isl3", "Inselreich", "Besitze 3 Inseln", func(g *Game) bool { return g.ownedIslands() >= 3 }},
	{"rich", "Reich wie Krösus", "Besitze 250.000 Credits", func(g *Game) bool { return g.Credits >= 250000 }},
	{"moon", "Ein kleiner Schritt", "Schalte die Mondbasis frei", func(g *Game) bool { return g.Other != nil }},
	{"he3", "Helium-Zeitalter", "Fördere Helium-3 auf dem Mond", func(g *Game) bool {
		_, mb := g.regionData(1)
		for _, b := range mb {
			if b.T == BHe3 && b.Status == StOK {
				return true
			}
		}
		return false
	}},
	{"pirate", "Piratenjäger", "Versenke ein Piratenschiff", func(g *Game) bool { return g.Stats.Pirates > 0 }},
	{"war", "Sieg zur See", "Versenke 3 feindliche Kriegsschiffe", func(g *Game) bool { return g.Stats.Warships >= 3 }},
	{"ally", "Diplomat", "Schließe ein Bündnis", func(g *Game) bool {
		for _, rv := range g.Rivals {
			if rv.Treaty == TreatyAlliance {
				return true
			}
		}
		return false
	}},
	{"fire", "Feuerwehr-Held", "Lösche 5 Brände", func(g *Game) bool { return g.Stats.Fires >= 5 }},
	{"research", "Forscherdrang", "Erforsche 6 Technologien", func(g *Game) bool { return g.techCount() >= 6 }},
	{"nachbar", "Schöner wohnen", "Ein Haus mit +20 Wohnqualität", func(g *Game) bool {
		for _, b := range g.B {
			if b.T == BHouse && b.Qual >= 20 {
				return true
			}
		}
		return false
	}},
	{"vision", "Visionen", "Die ersten Visionäre ziehen ein", func(g *Game) bool { return g.MaxPop[TVisionaere] > 0 }},
	{"vision500", "Arkologie", "500 Visionäre", func(g *Game) bool { return g.MaxPop[TVisionaere] >= 500 }},
	{"allresearch", "Zukunft gemeistert", "Erforsche alle Technologien", func(g *Game) bool { return g.techCount() >= NumTechs }},
	{"tutorial", "Musterschüler", "Schließe das Tutorial ab", func(g *Game) bool { return g.tut != nil && g.tut.Step >= len(tutSteps)-1 }},
	{"campaign", "Held des Archipels", "Beende die Kampagne", func(g *Game) bool { return g.Mode == ModeCampaign && g.Won }},
	{"blue", "Stadtplaner", "Baue 10 Blaupausen", func(g *Game) bool { return g.Stats.Blueprints >= 10 }},
}

type GameStats struct {
	Pirates, Warships, Fires, Blueprints int
}

func (g *Game) totalPop() int {
	n := 0
	for _, p := range g.Pop {
		n += p
	}
	return n
}

func (g *Game) techCount() int {
	n := 0
	for _, t := range g.Tech {
		if t {
			n++
		}
	}
	return n
}

var unlockedAch map[string]string // ID → Datum

func achPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	dir = filepath.Join(dir, "NovaArchipel")
	os.MkdirAll(dir, 0755)
	return filepath.Join(dir, "erfolge.json")
}

func loadAch() {
	if unlockedAch != nil {
		return
	}
	unlockedAch = map[string]string{}
	if b, err := os.ReadFile(achPath()); err == nil {
		json.Unmarshal(b, &unlockedAch)
	}
}

func (g *Game) checkAchievements(dt float64) {
	g.achT -= dt
	if g.achT > 0 {
		return
	}
	g.achT = 2
	loadAch()
	changed := false
	for _, a := range Achievements {
		if _, ok := unlockedAch[a.ID]; ok {
			continue
		}
		if a.Check(g) {
			unlockedAch[a.ID] = timeNowStr()
			changed = true
			g.Notify(T("Erfolg freigeschaltet: ")+T(a.Name)+" – "+a.Desc, hex(0xffd24a))
			PlaySfx(SfxUpgrade)
		}
	}
	if changed {
		if b, err := json.Marshal(unlockedAch); err == nil {
			os.WriteFile(achPath(), b, 0644)
		}
	}
}

func drawAchievements(c *Canvas, u *UIState, onClose func()) {
	loadAch()
	c.FillRect(0, 0, c.W, c.H, RGB{2, 6, 12}, 185)
	pw, ph := imin(1000, c.W-40), imin(660, c.H-30)
	px, py := c.W/2-pw/2, c.H/2-ph/2
	u.panel(c, px, py, pw, ph)
	c.Text(FSmall, px+24, py+16, Tf("%d VON %d FREIGESCHALTET", len(unlockedAch), len(Achievements)), cAccent)
	c.Text(FBig, px+24, py+34, "Erfolge", cText)
	if u.button(c, px+pw-130, py+20, 110, 34, "Schließen", true) || In.KeyHit[KEsc] {
		In.KeyHit[KEsc] = false
		onClose()
	}
	cols := 2
	cw := (pw - 60) / cols
	rh := imin(52, (ph-110)/((len(Achievements)+1)/2))
	for i, a := range Achievements {
		x := px + 24 + (i%cols)*(cw+12)
		y := py + 86 + (i/cols)*rh
		d, ok := unlockedAch[a.ID]
		bg := RGB{16, 22, 34}
		if ok {
			bg = RGB{40, 34, 14}
		}
		c.RoundRect(x, y, cw, rh-6, 8, bg, 220)
		ic := RGB{70, 80, 95}
		if ok {
			ic = hex(0xffd24a)
		}
		c.Circle(float64(x+22), float64(y+(rh-6)/2), 12, ic, 255)
		c.Circle(float64(x+22), float64(y+(rh-6)/2), 6, bg, 255)
		col := cText
		if !ok {
			col = RGB{130, 140, 155}
		}
		c.Text(FBold, x+44, y+4, a.Name, col)
		c.Text(FSmall, x+44, y+24, a.Desc, cDim)
		if ok {
			c.TextR(FSmall, x+cw-12, y+6, d, RGB{180, 160, 100})
		}
	}
}

// Für Vorschaubilder
func (g *Game) TriggerEventForShots(i int) {
	g.startEvent(gameEvents[i%len(gameEvents)])
}
