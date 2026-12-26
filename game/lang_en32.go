package game

// Neue Texte ab Version 3.2
func init() {
	for k, v := range map[string]string{
		"Helium-3": "Helium-3", "Megacity": "Megacity", "Diplomat": "Diplomat", "Mangel bei 1 Ware": "Shortage of 1 good",
		"Gourmet-Menüs": "Gourmet menus", "Haushaltsandroiden": "Household androids", "Hochtechnologie-Produktion": "High-tech production",
		"Sterneküche": "Star kitchen", "Androidenwerk": "Android factory", "Holo-Theater": "Holo theater", "Visionär": "Visionary", "Visionäre": "Visionaries",
		"Verwandelt Rationen und frische Kaffeebohnen in Gourmet-Menüs für die Visionäre. Häuser in der Nähe mögen den Duft.": "Turns rations and fresh coffee beans into gourmet menus for the visionaries. Nearby houses love the smell.",
		"Baut Haushaltsandroiden aus Mikrochips und Stahl.":                                                                   "Builds household androids from microchips and steel.",
		"Lichtshows unter der Kuppel. Dienstleistung für Visionäre und ein Gewinn für jedes Viertel.":                         "Light shows under the dome. A service for visionaries and a gain for every district.",
		"Gute Nachbarschaft": "Good neighborhood",
		"Bringe 12 Häuser auf mindestens +10 Wohnqualität – mit Grünanlagen und Abstand zu Fabriken.": "Raise 12 houses to at least +10 living quality – with parks and distance from factories.",
		"Stadt der Visionäre": "City of visionaries",
		"Erreiche 120 Visionäre. Sie ziehen nur in Häuser mit guter Wohnqualität.": "Reach 120 visionaries. They only move into houses with good living quality.",
		"Schöner wohnen": "Better living", "Ein Haus mit +20 Wohnqualität": "A house with +20 living quality",
		"Visionen": "Visions", "Die ersten Visionäre ziehen ein": "The first visionaries move in", "Arkologie": "Arcology", "500 Visionäre": "500 visionaries",
		"Kurze Wege": "Short distances", "Vorteile guter Standorte wirken 50 % stärker": "Advantages of good locations are 50 % stronger",
		"Tiefenbohrung": "Deep drilling", "Minen und Schrottsammler fördern 20 % mehr": "Mines and scrap collectors yield 20 % more",
		"Präzisionsanbau": "Precision farming", "Algenfarmen und Plantagen liefern 20 % mehr": "Algae farms and plantations yield 20 % more",
		"Handelsbörse": "Trade exchange", "Die Orion-Gilde zahlt 15 % mehr für deine Waren": "The Orion Guild pays 15 % more for your goods",
		"Vertikale Gärten": "Vertical gardens", "Grünanlagen bringen doppelte Wohnqualität": "Parks give twice the living quality",
		"Bürgernetz": "Citizen network", "Dienstgebäude erreichen 20 % mehr Umkreis": "Service buildings reach 20 % further",
		"Bildungsoffensive": "Education drive", "Labore liefern 50 % mehr Forschungspunkte": "Labs give 50 % more research points",
		"Festkultur": "Festive culture", "Zusätzlich erfüllte Bedürfnisse bringen doppelten Steuerbonus": "Extra fulfilled needs give double the tax bonus",
		"Abgasfilter": "Exhaust filters", "Fabriken stören ihre Umgebung nur noch halb so stark": "Factories disturb their surroundings only half as much",
		"Netzspeicher": "Grid storage", "Stromausfälle dauern nur noch 15 statt 40 Sekunden": "Blackouts last only 15 instead of 40 seconds",
		"Verbundpanzerung": "Composite armor", "Korvetten nehmen 30 % weniger Schaden": "Corvettes take 30 % less damage",
		"Leichtlaufrotoren": "Low-friction rotors", "Windturbinen liefern 50 % mehr Energie": "Wind turbines deliver 50 % more energy",
		"Wirtschaft": "Economy", "Gesellschaft": "Society", "Technik & Verteidigung": "Technology & defense",
		"Steuern: %.0f Credits/min": "Taxes: %.0f credits/min", "Wohnqualität %+.0f": "Living quality %+.0f", "Standort %+.0f %%": "Location %+.0f %%", "Standort": "Location",
		"Nichts in der Nähe wirkt auf dieses Haus.": "Nothing nearby affects this house.", "Jeder Punkt ändert die Steuern um 1 %.": "Each point changes taxes by 1 %.",
		"GRUNDBEDÜRFNISSE": "BASIC NEEDS", "AUSWAHL: %d VON %d NÖTIG": "CHOICE: %d OF %d NEEDED", "+%.0f %% Steuern": "+%.0f %% taxes",
		"Klick: an diese Bevölkerungsstufe liefern oder nicht.": "Click: supply this population tier or not.", "Abgewählte Waren bleiben für andere Stufen übrig.": "Deselected goods are left for other tiers.", "abgewählt": "deselected",
		": Grundbedürfnisse und genug aus der Auswahl erfüllen":                          ": fulfil basic needs and enough of the choice",
		"%s ziehen erst ab +%.0f Wohnqualität ein. Grünanlagen helfen, Fabriken stören.": "%s only move in from +%.0f living quality. Parks help, factories disturb.",
		"Zulieferer, Abnehmer oder ein Lager in der Nähe bringen Bonus.":                 "Suppliers, customers or a warehouse nearby give a bonus.",
		"Wohnqualität: %+.0f für Häuser im Umkreis von %.0f":                             "Living quality: %+.0f for houses within %.0f",
		"Einfluss, Energie, Versorgung, Brandschutz, Straßenanbindung, Nachbarschaft":    "Influence, energy, supply, fire protection, road access, neighborhood",
		"Nachbarschaft": "Neighborhood", "Häuser in der Nähe: %d (je %+.0f)": "Houses nearby: %d (%+.0f each)",
	} {
		enDict[k] = v
	}
}
