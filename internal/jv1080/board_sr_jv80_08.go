package jv1080

// boardSRJV8008 is the SR-JV80-08 "Keyboards of the 60s & 70s Collection"
// expansion board. The 255 patch names (index 0 = patch 001) are
// transcribed from Roland's patch listing
// doc/roland-expansion-board-sr-jv80-08-sr-jv80-08-patch-listing.pdf.
// (The PDF prints patch 152's number as "151", duplicating patch 151;
// corrected here by sequence position.) The card holds 255 patches,
// verified on the device; the listing ends at patch 255, there is no
// patch 256. The 255 wave names live in waves_sr_jv80_08.go.
var boardSRJV8008 = ExpansionBoard{
	Model: "SR-JV80-08",
	Name:  "Keyboards of the 60s & 70s Collection",
	Waves: waveNamesSRJV8008,
	Patches: []string{
		"Blues Perc", // 001
		"A LittleHelp", // 002
		"Big Pink B", // 003
		"Hush B3", // 004
		"Sly Family B", // 005
		"3 Dog B3", // 006
		"SanFrancisco", // 007
		"Full Stops", // 008
		"Head Up B3", // 009
		"Full Clique", // 010
		"So Very BS&T", // 011
		"R&R B3 1", // 012
		"Organ Banks", // 013
		"Express Way", // 014
		"85 8808 880", // 015
		"R&R B3 2", // 016
		"MelloDrama", // 017
		"B3 Sermon", // 018
		"British B3", // 019
		"All Skate!", // 020
		"Br.Ballad B3", // 021
		"Pure Bars", // 022
		"R&B B3", // 023
		"Felix Ballad", // 024
		"Fudge Ballad", // 025
		"B3 Nice Feel", // 026
		"85 5000 050", // 027
		"Theatrix", // 028
		"Barleycorn", // 029
		"Magic Carpet", // 030
		"All Star B3", // 031
		"BT & MG's B3", // 032
		"Bookin' B", // 033
		"Rock Steady", // 034
		"NICE L I00", // 035
		"Tenderness", // 036
		"Blue B", // 037
		"HeavyTraffic", // 038
		"Dyno Rotary", // 039
		"Concert B3", // 040
		"Salty Dog", // 041
		"Stevie's B3", // 042
		"Hang Twice", // 043
		"Let It B", // 044
		"LA Blues", // 045
		"Mellow Blues", // 046
		"PentaGospel", // 047
		"Sweet&Mellow", // 048
		"2B orNot2B3?", // 049
		"Green Bee", // 050
		"Whiter Shade", // 051
		"Fire Perc", // 052
		"Sunset Strip", // 053
		"B3 JazzSplit", // 054
		"Evil Ways", // 055
		"Dyno Perc 63", // 056
		"888+3rd", // 057
		"8888+3rd", // 058
		"House Organ", // 059
		"Easy to B", // 060
		"Harum Scarem", // 061
		"Green Eyed", // 062
		"8888+3rd Vel", // 063
		"Shine On B3", // 064
		"Procol Perc", // 065
		"Full Perc", // 066
		"Mellow 4'", // 067
		"ZomBee 3", // 068
		"Hi Harmonix", // 069
		"Rotary Banks", // 070
		"Gimme Some", // 071
		"Fuzzhead", // 072
		"Traffiking", // 073
		"B3powerOnOff", // 074
		"ToneWheelPno", // 075
		"Orgiano", // 076
		"TVA FX ORG", // 077
		"Animalistic", // 078
		"Animal Mod", // 079
		"Rising Sun", // 080
		"Surf Monkeys", // 081
		"Palisades", // 082
		"Soul Kitchen", // 083
		"BreakOnThru", // 084
		"Calif.Sun", // 085
		"Steppin'VX", // 086
		"Costello+Mod", // 087
		"VX Rotary", // 088
		"Archie's Mod", // 089
		"Telstar VX", // 090
		"Cheeseball", // 091
		"The Sham", // 092
		"Cheese Pad", // 093
		"Crummy Organ", // 094
		"VX Religion", // 095
		"Farfi Combo", // 096
		"RotaryCheese", // 097
		"Iron Farf", // 098
		"DancingQueen", // 099
		"PoorMan's B", // 100
		"Reggae Organ", // 101
		"Farf Lite", // 102
		"Wooly Farfy", // 103
		"Clark Farf", // 104
		"Pacemaker", // 105
		"Farf Celeste", // 106
		"Ham & Cheese", // 107
		"Rox Organ P", // 108
		"Rox Organ Ph", // 109
		"Rox Organ PH", // 110
		"Rox Organ L", // 111
		"Runaway", // 112
		"Ditty Doo", // 113
		"VX Wah Org", // 114
		"Suitcase 88", // 115
		"Rhodes mkV", // 116
		"ChorusRhodes", // 117
		"NY Rhodes", // 118
		"Touch Rhodes", // 119
		"Stage 73", // 120
		"Joe's Rhodes", // 121
		"Stiff Rhodes", // 122
		"Dirty Rhodes", // 123
		"Mr.Suitcase", // 124
		"Jazz Rhodes", // 125
		"HybridRhodes", // 126
		"Dyno Rhodes l", // 127
		"Dyno Rhodes 2", // 128
		"Dyno Rhodes 3", // 129
		"Ring Rhodes", // 130
		"LoungeRhodes", // 131
		"TremSuitcase", // 132
		"Preacher", // 133
		"Hard Rhodes", // 134
		"BalladRhodes", // 135
		"Wide Rhodes", // 136
		"Soft Fusion", // 137
		"Phase Rhodes", // 138
		"SpaceyRhodes", // 139
		"I'mNotinLove", // 140
		"VinylRhodes", // 141
		"BreadRhodes", // 142
		"MutroRhodes", // 143
		"Ray'sPno Bs", // 144
		"SynRhodes Bs.", // 145
		"Soft Wurly", // 146
		"What'd I say", // 147
		"Dry Wurly", // 148
		"Chorus Wurly", // 149
		"Acid Wurly", // 150
		"Hard Wurly", // 151
		"Tramp Wurly", // 152
		"Tremo Wurly", // 153
		"Smooth Wurly", // 154
		"Grungy Wurly", // 155
		"Breakin' Up", // 156
		"Dist Wurly 1", // 157
		"Dist Wurly 2", // 158
		"Dist Wurly 3", // 159
		"Dist Wurly 4", // 160
		"Whirling", // 161
		"RingMod Solo", // 162
		"Rider/Storm", // 163
		"Pnet Tee", // 164
		"Stereo Pnet", // 165
		"ShesNotThere", // 166
		"R&B Pnet", // 167
		"BrillantPnet", // 168
		"Rox+Pnet", // 169
		"Rox Piano 1", // 170
		"Rox Vinyl", // 171
		"Rox Piano 2", // 172
		"Crummy Piano", // 173
		"Rox Lute", // 174
		"Rox Lute Ch.", // 175
		"Rox Full+Acc", // 176
		"Rox Pi/Ha", // 177
		"Carpet Crawl", // 178
		"Rox Jacuzzi", // 179
		"TrickOf Tail", // 180
		"Rho/Wurl/Rox", // 181
		"Rox Chorus", // 182
		"Rox Harpsi", // 183
		"Farfi Harpsi", // 184
		"Octa Harpsi", // 185
		"VX Harpsi", // 186
		"PowerHowers", // 187
		"Rox Grinder", // 188
		"Clav 1", // 189
		"Clav 2", // 190
		"Clav 3", // 191
		"Clav 4", // 192
		"Clav 5", // 193
		"Clav 6", // 194
		"Clav 7", // 195
		"Phase Clav 1", // 196
		"Rich Clav", // 197
		"Vibraclav", // 198
		"Mute Clav 1", // 199
		"Mute Clav 2", // 200
		"Flange Clav", // 201
		"Comp Clav", // 202
		"Space Clav", // 203
		"Mute Clav 3", // 204
		"Bass Clav", // 205
		"Phase Clav 2", // 206
		"Brite Clav", // 207
		"WahWah Clavl", // 208
		"WahWah Clav2", // 209
		"Clv/Pnet Sp", // 210
		"Clv/PnetDuol", // 211
		"Clv/PnetDuo2", // 212
		"TronStrg ENS", // 213
		"Tron Str Dry", // 214
		"Rotary Tron I", // 215
		"Rotary Tron2", // 216
		"St.Tron Dry", // 217
		"TronOctStack", // 218
		"Smooth Tron 1", // 219
		"Smooth Tron 2", // 220
		"Slow Tron", // 221
		"SymphonicTrn", // 222
		"Moody Tron", // 223
		"Warm Tape", // 224
		"Tron Vls Dry", // 225
		"Mello Vlns", // 226
		"Tron Cello", // 227
		"Mello Cello", // 228
		"Tron Quartet", // 229
		"Tron Orch", // 230
		"DrySt /Choir", // 231
		"Tron Vox", // 232
		"Wet & Wiggly", // 233
		"TronChoirDry", // 234
		"Tron Choir", // 235
		"Old Choir", // 236
		"FatTronChoir", // 237
		"Choir Blend", // 238
		"Slow Choir", // 239
		"Retroactive", // 240
		"LamenTron", // 241
		"Anthem", // 242
		"Space Tron", // 243
		"MelloMemries", // 244
		"5th Tron Str", // 245
		"Tron Vortex", // 246
		"PlanetClaire", // 247
		"Rox Strings", // 248
		"Harpsiphase", // 249
		"Cheep Phazer", // 250
		"Swimming Bee", // 251
		"Old Lead", // 252
		"Organ Lead", // 253
		"Tekno Cheese", // 254
		"33 RPM", // 255
	},
}
