package jv1080

// boardSRJV8012 is the SR-JV80-12 "Hip Hop Collection" expansion board.
// The 256 patch names (index 0 = patch 001) are transcribed from Roland's
// patch listing doc/roland-expansion-board-sr-jv80-12-hiphop-collection-
// patch-listing-1.pdf. (The PDF prints patch 152 "JUNO Pluck" as "151";
// corrected here by sequence position.) The 255 wave names live in
// waves_sr_jv80_12.go.
var boardSRJV8012 = ExpansionBoard{
	Model: "SR-JV80-12",
	Name:  "Hip Hop Collection",
	Waves: waveNamesSRJV8012,
	Patches: []string{
		"Phat Boyz", // 001
		"Saxy Hit", // 002
		"Scream!", // 003
		"Jazzman", // 004
		"TripRide", // 005
		"Hop Chop", // 006
		"MCnDaHse", // 007
		"ColdBuzz", // 008
		"Moovin'", // 009
		"PhuzzPhat", // 010
		"Space Dub", // 011
		"DogCatchr", // 012
		"Ol'SciFi", // 013
		"Crawl'n", // 014
		"Mystery", // 015
		"Kingston", // 016
		"Slicer PB", // 017
		"Trip Bump", // 018
		"Bacon", // 019
		"Back Seat", // 020
		"SloMo Grv", // 021
		"Squash", // 022
		"WahHoo", // 023
		"Ringn Kit", // 024
		"Wicked", // 025
		"HipHpDJ", // 026
		"Kick It", // 027
		"Vintage 1", // 028
		"Slammin", // 029
		"Homie", // 030
		"Street Bt", // 031
		"Urban 2", // 032
		"Rastatube", // 033
		"HH LoFi", // 034
		"Yo!", // 035
		"Pumpin'", // 036
		"WiddimWet", // 037
		"VoxMachin", // 038
		"HmBeatBox", // 039
		"Blow Hard", // 040
		"WaterKing", // 041
		"FunkyYeh", // 042
		"Funky #&!", // 043
		"SnakySplt", // 044
		"Dirty Lp", // 045
		"Dirty Lp", // 046
		"Projects", // 047
		"Toy LP", // 048
		"Effectn'", // 049
		"Bender", // 050
		"Da Dope!", // 051
		"BigBeauty", // 052
		"Vintage 2", // 053
		"Clubbin'", // 054
		"StreetRok", // 055
		"Boom Town", // 056
		"Wash&Wax", // 057
		"Ya Mon", // 058
		"Head Bobn", // 059
		"Pure Phat", // 060
		"Box Beat", // 061
		"InsectKng", // 062
		"Fractured", // 063
		"Go!", // 064
		"FunkyBnd", // 065
		"Sub-Loop", // 066
		"RazrMaid", // 067
		"Club Mix", // 068
		"Wiggler", // 069
		"Respect", // 070
		"Gargle", // 071
		"Shout Out", // 072
		"Come On", // 073
		"Echo Mix", // 074
		"Ohyea", // 075
		"JnglCruz", // 076
		"Get Busy", // 077
		"Slippery", // 078
		"DopedMetl", // 079
		"Thin Lead", // 080
		"HseShffle", // 081
		"LP Piano", // 082
		"HoppyJazz", // 083
		"AftrHours", // 084
		"AlienLoop", // 085
		"Gringely", // 086
		"The Fedz", // 087
		"CatsnMice", // 088
		"SlapySlop", // 089
		"FourHands", // 090
		"Skreem It", // 091
		"Play W/Me", // 092
		"SawBells", // 093
		"BumpnNite", // 094
		"Loops Menu 1", // 095
		"Loops Menu 2", // 096
		"Juno Bass 1", // 097
		"Juno Bass 2", // 098
		"Juno Bass 3", // 099
		"Squarz Bass", // 100
		"Da Juno Bass", // 101
		"Juno Bass 4", // 102
		"Sub Bass 2", // 103
		"PhazSub Bass", // 104
		"Arrpy Bass", // 105
		"Growl Bass", // 106
		"Tick Bass 2", // 107
		"Multi Bass 2", // 108
		"Plop Bass", // 109
		"Low Bass", // 110
		"PulsenSub", // 111
		"Whappy Bass", // 112
		"LoPulse Bass", // 113
		"JX Bass", // 114
		"Incarcerated", // 115
		"Twist Bass", // 116
		"808Kick Bass", // 117
		"Bomd Bass", // 118
		"DBass/Lead", // 119
		"Saw Mill", // 120
		"Lo-Fi A.Bass", // 121
		"Hiphop EP 1", // 122
		"Hiphop EP 2", // 123
		"Soft Rhodes2", // 124
		"MellowTrem", // 125
		"Echo Rhodes1", // 126
		"Echo Rhodes2", // 127
		"StackRhodes2", // 128
		"Rotary Rhode", // 129
		"Sweet Rhodes", // 130
		"Hard Rhodes2", // 131
		"Wawa EPiano", // 132
		"Shifter EP", // 133
		"My Duck", // 134
		"Comp Piano", // 135
		"Happy Piano", // 136
		"Bad Piano", // 137
		"Roto B", // 138
		"Old Organ 2", // 139
		"Acid D'Organ", // 140
		"Spinning ORG", // 141
		"Buzz Organ", // 142
		"Duck Clav", // 143
		"Mu-Klav", // 144
		"Juno Melody", // 145
		"Weez Synkomp", // 146
		"Doe P. Synth", // 147
		"Cheap Syncom", // 148
		"JUNO Keys", // 149
		"CheepnSquare", // 150
		"Arrpy Synth", // 151
		"JUNO Pluck", // 152
		"R&B Pluck", // 153
		"Dink Melodie", // 154
		"Juno ChoBell", // 155
		"Analog Bells", // 156
		"RadioSymphny", // 157
		"Silky Synthy", // 158
		"JUNOStrings2", // 159
		"SoftStrings2", // 160
		"HorrorString", // 161
		"JU&JP Phase", // 162
		"Juno X", // 163
		"PulsingPhase", // 164
		"Slidin' Bye", // 165
		"Bad Girls", // 166
		"Dummy", // 167
		"Shimmering", // 168
		"40's Chord", // 169
		"30's Tpt", // 170
		"Brass Boyz", // 171
		"Dist Brass", // 172
		"30's BrsFall", // 173
		"Freakout Sax", // 174
		"4Way SaxHits", // 175
		"Lo-Fi Hits", // 176
		"Brass 4 You!", // 177
		"Hit Menu", // 178
		"da Alarm", // 179
		"Ray-gun", // 180
		"Scientist", // 181
		"DJ stuff", // 182
		"Skratchy", // 183
		"Cwisp 4 Toot", // 184
		"Eerie Hits", // 185
		"MarchingBand", // 186
		"Spooky Hits", // 187
		"Old Fool", // 188
		"Velo Hit", // 189
		"Killer Bees", // 190
		"Voice Menu", // 191
		"DJ Voc", // 192
		"1234 x4", // 193
		"Big Mouths!", // 194
		"Funky Voxzy", // 195
		"Baby...?", // 196
		"Good eve...?", // 197
		"SubtleAccnts", // 198
		"Dust Bunnies", // 199
		"Gtr Fx Menu", // 200
		"SquelchCry", // 201
		"Dual Crunchy", // 202
		"Chunky Split", // 203
		"Power 2000", // 204
		"Dist-A-Vox", // 205
		"Smooth Strat", // 206
		"WahWahMelo", // 207
		"Solo Sine", // 208
		"Sat.Nite Ld", // 209
		"Lo Budg ld", // 210
		"JUNO Soft Ld", // 211
		"SH-2000 2", // 212
		"JU Reso Ld 1", // 213
		"JU Reso Ld 2", // 214
		"Synfunk Lead", // 215
		"Hard Hat", // 216
		"Sus Harmons", // 217
		"Flying 5th", // 218
		"CheapRomance", // 219
		"BudgetSynfny", // 220
		"Spellcaster", // 221
		"Traf", // 222
		"CrazyBaby", // 223
		"HOP Haunting", // 224
		"Roarn Tibet", // 225
		"Mr.Underhill", // 226
		"PyrmidBuildr", // 227
		"Wippa Snappa", // 228
		"Funky Santa", // 229
		"Breathalizer", // 230
		"Toy Chest", // 231
		"Radio Break", // 232
		"Glass Tracks", // 233
		"Bad Boys", // 234
		"The Heist", // 235
		"Bristol 1", // 236
		"Bristol 2", // 237
		"Evil Storm", // 238
		"Lunar Surf", // 239
		"Dogs Of Doom", // 240
		"Cat Song", // 241
		"Short Waves", // 242
		"Sleepers", // 243
		"SpacePeepers", // 244
		"EarlyEvening", // 245
		"Radioactive", // 246
		"Lift Off!", // 247
		"Swamp World", // 248
		"ScrapDrumKit", // 249
		"Kick Menu", // 250
		"Snare Menu 1", // 251
		"Snare Menu 2", // 252
		"Rim&Clp Menu", // 253
		"HH&Cym Menu", // 254
		"Tom Menu", // 255
		"Perc. Menu", // 256
	},
}
