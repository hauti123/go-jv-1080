package jv1080

// waveNamesSRJV8012 are the 255 wave names of the SR-JV80-12 "Hip Hop
// Collection" expansion board, transcribed from Roland's wave listing
// doc/roland-expansion-board-sr-jv80-12-hiphop-collection-wave-listing-1.pdf
// (wave group 2 = EXP, wave group ID 2 = slot XP-C). Index 0 of the slice
// is wave number 1. (The fax PDF prints wave 152's number as "15";
// corrected here by sequence position.)
var waveNamesSRJV8012 = []string{
	"Phrase MENU1", // 001
	"Phrase MENU2", // 002
	"Phrase MENU3", // 003
	"61:Slow Grv", // 004
	"75:BoomRvBel", // 005
	"76:TrpHpKikn", // 006
	"78:NinjaBrek", // 007
	"80:Thump Grv", // 008
	"80:MetalHead", // 009
	"81:Ringn Kit", // 010
	"83:Big & Bad", // 011
	"83:HmBeatBx1", // 012
	"83:Poing Snr", // 013
	"85:Homie", // 014
	"85:Snr Wall", // 015
	"86:Street 16", // 016
	"86:Bubbles", // 017
	"88:TrenchTwn", // 018
	"88:Cut Hats", // 019
	"88:Yo!", // 020
	"88:Crackl'n", // 021
	"88:HmBeatBx2", // 022
	"89:BuzyFunky", // 023
	"89:Slamn'Grv", // 024
	"90:Swingn", // 025
	"90:NoizyBoys", // 026
	"90:Swingdirt", // 027
	"91:NotopHpHp", // 028
	"91:Cruis'n", // 029
	"91:Uptown", // 030
	"91:BigBeauty", // 031
	"92:Jazzman", // 032
	"92:Overring", // 033
	"92:Boom Town", // 034
	"92:Too Big", // 035
	"94:Ya Mon", // 036
	"95:Head Bobn", // 037
	"95:Pure Phat", // 038
	"96:PlainJane", // 039
	"96:Jane 2", // 040
	"98:Funkster1", // 041
	"98:Funkster2", // 042
	"104:BigBottm", // 043
	"104:Respect", // 044
	"104:Riddim", // 045
	"108:Gargle", // 046
	"JUNO Bass 1", // 047
	"JUNO Bass Lp", // 048
	"Moogish", // 049
	"JUNO Bass 2", // 050
	"JUNO Bs 2 Lp", // 051
	"Big Saw Bass", // 052
	"Big SawBs 2", // 053
	"JUNO Sine Bs", // 054
	"Pure EP", // 055
	"Org Rhodes", // 056
	"Lo-Fi Wurly", // 057
	"JUNO 60 Buzz", // 058
	"JUNO Pulse 5", // 059
	"Funky JUNO", // 060
	"Mellow JUNO", // 061
	"JUNO Strings", // 062
	"JUNO Str Lp", // 063
	"Dist Gtr Chd", // 064
	"Gtr FX MENU", // 065
	"Wah Gtr Lp 1", // 066
	"Wah Gtr Lp 2", // 067
	"Wah Gtr A", // 068
	"Wah Gtr B", // 069
	"D.GtrUpwhine", // 070
	"Gtr Thumper", // 071
	"Lo-Fi RoomTp", // 072
	"Hit MENU 1", // 073
	"Hit MENU 2", // 074
	"Brass Fall 2", // 075
	"Smear Hit 1", // 076
	"Smear Hit 2", // 077
	"LoFi MinorHt", // 078
	"BrassVox Hit", // 079
	"Brass Hit Lp", // 080
	"Mean Brs Hit", // 081
	"Sax Lick 1", // 082
	"Sax Lick 2", // 083
	"Sax Cry", // 084
	"Sax Blast", // 085
	"Sax Blast Lp", // 086
	"HipHop Alarm", // 087
	"Cuica Hit", // 088
	"Breath Hit", // 089
	"Bauw Hit", // 090
	"ClassicHseHt", // 091
	"JUNO Blip 1", // 092
	"JUNO Blip 2", // 093
	"Sci-Fi 2", // 094
	"Slice of Trp", // 095
	"Rattle Hit", // 096
	"P.Phatt Hit", // 097
	"BD Scratch", // 098
	"SD Scratch", // 099
	"Tape Stop 2", // 100
	"BasicScratch", // 101
	"Scratch Loop", // 102
	"Record Noiz", // 103
	"EFX Tom Lp", // 104
	"Hip Hop Ride", // 105
	"P5 Noise 3", // 106
	"Toy Gun 1", // 107
	"Toy Gun 2", // 108
	"GeigerCountr", // 109
	"GlassBreakLp", // 110
	"Voice MENU 1", // 111
	"Voice MENU 2", // 112
	"Voice MENU 3", // 113
	"1,2,3,4", // 114
	"Kick it!", // 115
	"Come on!", // 116
	"Funky!", // 117
	"Crazy!", // 118
	"DJ!", // 119
	"Go!", // 120
	"Stop!", // 121
	"Good Eve", // 122
	"Yeah!", // 123
	"Dirty Laugh", // 124
	"Female Laugh", // 125
	"Ow!", // 126
	"Pretty Aou!", // 127
	"Singing Ahh", // 128
	"Oh Yeah!", // 129
	"Hoo!", // 130
	"Say Yeah!", // 131
	"Scream!", // 132
	"Baby!", // 133
	"Get on Up", // 134
	"MC!", // 135
	"Give it Up", // 136
	"Canvas Laugh", // 137
	"BeatBox Kick", // 138
	"BeatBox Hat", // 139
	"BeatBox Snr1", // 140
	"BeatBox Snr2", // 141
	"BeatBox Rim", // 142
	"BeatBox Kik2", // 143
	"BeatBox Perc", // 144
	"B.Box Shaker", // 145
	"Chiki!", // 146
	"Ahhhhhh", // 147
	"B.Box OpHat", // 148
	"Kick MENU 1", // 149
	"Kick MENU 2", // 150
	"Jungle Kick", // 151
	"Hip Kick", // 152
	"Ninja Kick", // 153
	"Break Kick", // 154
	"Funky Kick", // 155
	"Slamn'Kick 1", // 156
	"Too Big Kick", // 157
	"Boom Kick", // 158
	"FarNear Kick", // 159
	"Slamn'Kick 2", // 160
	"Hall Kick 1", // 161
	"Dance Kick 4", // 162
	"Thump Kick", // 163
	"PurePhatKick", // 164
	"Hall Kick 2", // 165
	"Plastic Kick", // 166
	"ElectricKick", // 167
	"TR808 Kick 3", // 168
	"TR808 KickLp", // 169
	"TR707 Kick 3", // 170
	"Lo-Fi Kick", // 171
	"Snare MENU 1", // 172
	"Snare MENU 2", // 173
	"Snare MENU 3", // 174
	"HpHpJazzySnr", // 175
	"DR Snare 1", // 176
	"DR Snare 2", // 177
	"RealJazz Snr", // 178
	"Ragga Snr 3", // 179
	"HipHop Snr 3", // 180
	"TightBoomSnr", // 181
	"Slamn' Snr", // 182
	"PurePhat Snr", // 183
	"R&B Snare", // 184
	"Hi Snare", // 185
	"DR Disco Snr", // 186
	"Cruis'n Snr", // 187
	"Overring Snr", // 188
	"Cut Hats Snr", // 189
	"Scrap Snr", // 190
	"Machine Snr", // 191
	"DanceHallSnr", // 192
	"Dance Snr 1", // 193
	"Big Snare", // 194
	"Flat Snare", // 195
	"HipHop Snr 4", // 196
	"DistortedSnr", // 197
	"Dance Snr 2", // 198
	"Sizzle Snr", // 199
	"Break Snr", // 200
	"Whack Snr 2", // 201
	"Real Snare", // 202
	"TR808 Snr 5", // 203
	"TR808 Snr 6", // 204
	"TR808 Snr 7", // 205
	"TR606 Snr 4", // 206
	"Electro Snr", // 207
	"Echo Snare", // 208
	"TooBig Snr", // 209
	"Rim MENU", // 210
	"Bright Rim", // 211
	"Ragga Rim 1", // 212
	"TR808 Rim 2", // 213
	"Ragga Rim 2", // 214
	"Lo-Fi Rim", // 215
	"Sizzle Rim", // 216
	"Real Rim", // 217
	"Clap MENU", // 218
	"Funk Clap", // 219
	"HipHop Clap", // 220
	"Crackhed", // 221
	"MC Clap", // 222
	"TR909 Clap 2", // 223
	"HH/Cym MENU", // 224
	"Overlord", // 225
	"Real Hat", // 226
	"Lil' Hat", // 227
	"Garbage Hat", // 228
	"Ninja Hat", // 229
	"Junk Hat", // 230
	"Ragga ClHat", // 231
	"Rock OpHat", // 232
	"HipHopMedHat", // 233
	"CR78 Hat", // 234
	"TR909 OpHat", // 235
	"TR909 Cymbal", // 236
	"TR808 Cymbal", // 237
	"Ragga Crash", // 238
	"Lo-Fi Ride", // 239
	"Tom MENU", // 240
	"TR909 Tom", // 241
	"TR808 Tom", // 242
	"TR606 Tom 2", // 243
	"Electro Tom", // 244
	"Garbage Tom", // 245
	"Perc. MENU", // 246
	"TR808Claves2", // 247
	"TR808 Cowbel", // 248
	"Tamb.Short 2", // 249
	"Tamb. Long 2", // 250
	"CR78 Tamb 2", // 251
	"Jingle Bell", // 252
	"Belltree", // 253
	"Funky Tri", // 254
	"TR727Quijada", // 255
}
