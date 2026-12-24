package game

// Neue Texte ab Version 3.1
func init() {
	for k, v := range map[string]string{
		"Tourismus": "Tourism", "Unterhalt der Schiffe": "Ship upkeep", "Verwaltung (ab 200 Einwohnern)": "Administration (from 200 residents)",
		"Deine Kasse ist im Minus! Die Produktion sinkt um 30 %, bis die Schulden bezahlt sind.": "You are in debt! Production drops by 30 % until the debt is paid.",
		"Expansion": "Expansion", "Oberflächentexturen": "Surface textures",
		"Rechte Maustaste ziehen: Kamera schieben  ·  Mittlere Maustaste: drehen und neigen  ·  Mausrad: zoomen": "Drag right mouse: pan camera  ·  Middle mouse: rotate and tilt  ·  Mouse wheel: zoom",
		"Mittlere Maustaste ziehen – Kamera drehen und neigen (auch Q / E)":                                      "Drag middle mouse button – rotate and tilt camera (also Q / E)",
		"Modulbauweise": "Modular construction", "Gebäude sind 40 % schneller fertig": "Buildings finish 40 % faster",
		"Ressourcenkreislauf": "Resource cycle", "Bewohner verbrauchen 15 % weniger Waren": "Residents consume 15 % fewer goods",
		"Forschungsnetzwerk": "Research network", "+30 % Forschungspunkte": "+30 % research points",
		"Archipel-Tourismus": "Archipelago tourism", "+45 Credits/min je Kolonie": "+45 credits/min per colony",
		"Unbekanntes Signal": "Unknown signal", "Ein Langstreckensensor empfängt ein schwaches Signal aus dem offenen Meer.": "A long-range sensor picks up a faint signal from the open sea.",
		"Drohne losschicken (800 Credits)": "Send a drone (800 credits)", "Ignorieren": "Ignore",
		"Das Wrack der Elysium": "The wreck of the Elysium",
		"Die Drohne hat das Wrack des Forschungsschiffs Elysium gefunden. Für eine Bergung bleibt nur Zeit für eine Sache.": "The drone found the wreck of the research ship Elysium. There is only time to salvage one thing.",
		"Fracht bergen (+25 Stahl, +15 Mikrochips)": "Salvage the cargo (+25 steel, +15 microchips)", "Datenspeicher sichern (+40 Forschungspunkte)": "Secure the data (+40 research points)",
		"Gleiter-Rennen": "Glider race", "Die Piloten der Inseln möchten ein Rennen rund um das Archipel austragen.": "The island pilots want to hold a race around the archipelago.",
		"Preisgeld stiften (1.500 Credits)": "Sponsor the prize (1,500 credits)", "Zu gefährlich": "Too dangerous", "Siegerehrung": "Award ceremony",
		"Das Rennen war ein voller Erfolg! Tausende wollen die Siegerehrung sehen.": "The race was a huge success! Thousands want to see the award ceremony.",
		"Freier Eintritt (+15 % Steuern für 5 Minuten)":                             "Free admission (+15 % taxes for 5 minutes)", "Tickets verkaufen (+2.600 Credits)": "Sell tickets (+2,600 credits)",
		"Algenblüte": "Algae bloom", "Warmes Wasser lässt vor der Küste Unmengen an Algen wachsen.": "Warm water makes vast amounts of algae grow off the coast.",
		"Ernten (+40 Algen)": "Harvest (+40 algae)", "Erforschen (+12 Forschungspunkte)": "Study it (+12 research points)",
		"Fachkräftemangel": "Skills shortage", "Den Betrieben fehlen ausgebildete Leute. Ein Ausbildungszentrum würde helfen.": "Facilities lack trained people. A training center would help.",
		"Ausbildung fördern (3.500 Credits, +15 % Produktion für 10 Minuten)": "Fund training (3,500 credits, +15 % production for 10 minutes)", "Abwarten (-10 % Produktion für 5 Minuten)": "Wait and see (-10 % production for 5 minutes)",
		"Softwarefehler im Hafen": "Software fault in the harbor", "Die Kransteuerung meldet merkwürdige Fehler. Noch läuft alles.": "The crane control reports strange errors. Everything still works.",
		"Experten rufen (1.200 Credits)": "Call experts (1,200 credits)", "Wird schon gutgehen": "It'll be fine", "Systemausfall": "System failure",
		"Der ignorierte Softwarefehler hat die Kransteuerung lahmgelegt.": "The ignored software fault has shut down the crane control.",
		"Notfallteam (2.500 Credits)":                                     "Emergency team (2,500 credits)", "Aussitzen (-30 % Produktion für 4 Minuten)": "Sit it out (-30 % production for 4 minutes)",
		"Alte Samenbank": "Old seed bank", "Taucher haben eine versiegelte Samenbank aus dem Jahr 2041 gefunden.": "Divers found a sealed seed bank from the year 2041.",
		"Aussäen (+25 Kaffeebohnen, +25 Biofasern)": "Sow the seeds (+25 coffee beans, +25 bio fibers)", "Den Forschern geben (+18 Forschungspunkte)": "Give them to the researchers (+18 research points)",
		"Sturmflüchtlinge": "Storm refugees", "Ein Boot mit Familien von einer überfluteten Nachbarinsel bittet um Hilfe.": "A boat with families from a flooded neighboring island asks for help.",
		"Aufnehmen (-20 Nahrung, -20 Reinwasser, +15 % Steuern für 5 Minuten)": "Take them in (-20 food, -20 clean water, +15 % taxes for 5 minutes)", "Weiterfahrt bezahlen (600 Credits)": "Pay for their onward journey (600 credits)",
		"Lichtkunst am Hafen": "Light art at the harbor", "Eine Künstlerin will die Hafenanlage in ein leuchtendes Kunstwerk verwandeln.": "An artist wants to turn the harbor into a glowing work of art.",
		"Fördern (1.800 Credits)": "Fund it (1,800 credits)", "Ein Besuchermagnet": "A visitor magnet", "Das Lichtkunstwerk zieht Gäste von allen Inseln an.": "The light artwork draws guests from every island.",
		"Abendmarkt eröffnen (+3.500 Credits)": "Open a night market (+3,500 credits)", "Kunstschule gründen (+25 Forschungspunkte)": "Found an art school (+25 research points)",
		"noch %d:%02d": "%d:%02d left", "Meldungen (%d)": "Messages (%d)", "Tag %d %02d:%02d": "Day %d %02d:%02d",
		"Produktion: %.1f   Verbrauch: %.1f pro Minute": "Production: %.1f   Consumption: %.1f per minute",
		"Vorrat reicht noch etwa %d Minuten":            "Stock lasts about %d more minutes", "Mangel bei %d Waren": "Shortage of %d goods",
	} {
		enDict[k] = v
	}
}
