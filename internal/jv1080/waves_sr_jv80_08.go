package jv1080

// waveNamesSRJV8008 are the 255 wave names of the SR-JV80-08 "Keyboards
// of the 60s & 70s Collection" expansion board, transcribed from
// Roland's wave listing
// doc/roland-expansion-board-sr-jv80-08-sr-jv80-08-waveform-listing.pdf
// (wave group 2 = EXP, wave group ID = board number 8). Index 0 of the
// slice is wave number 1. (The PDF prints wave 166 as "Wurly 1 p C" and
// wave 169 as "Wurly 2 f C"; corrected here to "Wurly 1 f C" and
// "Wurly 2 p C" following the naming pattern of the neighboring waves.)
var waveNamesSRJV8008 = []string{
	"B3 1 A", // 001
	"B3 1 B", // 002
	"B3 1 C", // 003
	"B3 2 A", // 004
	"B3 2 B", // 005
	"B3 2 C", // 006
	"B3 Ch A", // 007
	"B3 Ch B", // 008
	"B3 Ch C", // 009
	"B3 2 FL A", // 010
	"B3 2 FL B", // 011
	"B3 2 FL C", // 012
	"B3 3 A", // 013
	"B3 3 B", // 014
	"B3 3 C", // 015
	"B3 3 FL A", // 016
	"B3 3 FL B", // 017
	"B3 3 FL C", // 018
	"B3 4", // 019
	"B3 5 A", // 020
	"B3 5 B", // 021
	"B3 5 C", // 022
	"B3 6 A", // 023
	"B3 6 B", // 024
	"B3 6 C", // 025
	"B3 7 A", // 026
	"B3 7 B", // 027
	"B3 7 C", // 028
	"B3 7 FL A", // 029
	"B3 7 FL B", // 030
	"B3 7 FL C", // 031
	"B3 8 A", // 032
	"B3 8 B", // 033
	"B3 8 C", // 034
	"B3 8 Ch A", // 035
	"B3 8 Ch B", // 036
	"B3 8 Ch C", // 037
	"B3 8 FL A", // 038
	"B3 8 FL B", // 039
	"B3 8 FL C", // 040
	"B3 9", // 041
	"B3 10 A", // 042
	"B3 10 B", // 043
	"B3 10 C", // 044
	"B3 10 Ch A", // 045
	"B3 10 Ch B", // 046
	"B3 10 Ch C", // 047
	"B3 10 FL A", // 048
	"B3 10 FL B", // 049
	"B3 10 FL C", // 050
	"B3 11", // 051
	"B3 Perc 1 A", // 052
	"B3 Perc 1 B", // 053
	"B3 Perc 1 C", // 054
	"B3 Perc 2 A", // 055
	"B3 Perc 2 B", // 056
	"B3 Perc 2 C", // 057
	"B3 Perc 3 A", // 058
	"B3 Perc 3 B", // 059
	"B3 Perc 3 C", // 060
	"B3 Perc3FL A", // 061
	"B3 Perc3FL B", // 062
	"B3 Perc3FL C", // 063
	"B3 12", // 064
	"B3 13", // 065
	"B3 14 A", // 066
	"B3 14 B", // 067
	"B3 14 C", // 068
	"B3 14 Ch A", // 069
	"B3 14 Ch B", // 070
	"B3 14 Ch C", // 071
	"B3 14 FL A", // 072
	"B3 14 FL B", // 073
	"B3 14 FL C", // 074
	"B3 15 A", // 075
	"B3 15 B", // 076
	"B3 15 C", // 077
	"B3 15 Ch A", // 078
	"B3 15 Ch B", // 079
	"B3 15 Ch C", // 080
	"B3 15 FL A", // 081
	"B3 15 FL B", // 082
	"B3 15 FL C", // 083
	"B3 16", // 084
	"B3 17", // 085
	"B3 18", // 086
	"B3 19 A", // 087
	"B3 19 B", // 088
	"B3 19 C", // 089
	"B3 Harm 1", // 090
	"B3 Harm 2 A", // 091
	"B3 Harm 2 B", // 092
	"B3 Harm 2 C", // 093
	"B3 Harm 3 A", // 094
	"B3 Harm 3 B", // 095
	"B3 Harm 3 C", // 096
	"B3 Harm3FL A", // 097
	"B3 Harm3FL B", // 098
	"B3 Harm3FL C", // 099
	"B3 Click", // 100
	"VX Organ 1 A", // 101
	"VX Organ 1 B", // 102
	"VX Organ 1 C", // 103
	"VX Organ 2 A", // 104
	"VX Organ 2 B", // 105
	"VX Organ 2 C", // 106
	"VX Organ 3 A", // 107
	"VX Organ 3 B", // 108
	"VX Organ 3 C", // 109
	"VX Organ 4 A", // 110
	"VX Organ 4 B", // 111
	"VX Organ 4 C", // 112
	"VX Harpsi A", // 113
	"VX Harpsi B", // 114
	"VX Harpsi C", // 115
	"VX Org Bs A", // 116
	"VX Org Bs B", // 117
	"VX Org Bs C", // 118
	"Farf Organ 1", // 119
	"Farf Organ 2", // 120
	"Farf Organ 3", // 121
	"Farf Organ 4", // 122
	"FarfClar16'A", // 123
	"FarfClar16'B", // 124
	"FarfClar16'C", // 125
	"Farf Organ 5", // 126
	"Farf Organ 6", // 127
	"Farf Organ 7", // 128
	"Farf Organ 8", // 129
	"FarfFlut8' A", // 130
	"FarfFlut8' B", // 131
	"FarfFlut8' C", // 132
	"Farf 8'+2'", // 133
	"Farf 8'+4'", // 134
	"Farf 8'+5th", // 135
	"Farf Noise", // 136
	"Suitcase p A", // 137
	"Suitcase p B", // 138
	"Suitcase p C", // 139
	"Suitcase mfA", // 140
	"Suitcase mfB", // 141
	"Suitcase mfC", // 142
	"Suitcase f A", // 143
	"Suitcase f B", // 144
	"Suitcase f C", // 145
	"Stage p A", // 146
	"Stage p B", // 147
	"Stage p C", // 148
	"Stage f A", // 149
	"Stage f B", // 150
	"Stage f C", // 151
	"RhodesBs p A", // 152
	"RhodesBs p B", // 153
	"RhodesBs p C", // 154
	"RhodesBs f A", // 155
	"RhodesBs f B", // 156
	"RhodesBs f C", // 157
	"Wurly 1 p A", // 158
	"Wurly 1 p B", // 159
	"Wurly 1 p C", // 160
	"Wurly 1 mf A", // 161
	"Wurly 1 mf B", // 162
	"Wurly 1 mf C", // 163
	"Wurly 1 f A", // 164
	"Wurly 1 f B", // 165
	"Wurly 1 f C", // 166
	"Wurly 2 p A", // 167
	"Wurly 2 p B", // 168
	"Wurly 2 p C", // 169
	"Wurly 2 mf A", // 170
	"Wurly 2 mf B", // 171
	"Wurly 2 mf C", // 172
	"Wurly 2 f A", // 173
	"Wurly 2 f B", // 174
	"Wurly 2 f C", // 175
	"Pnet p A", // 176
	"Pnet p B", // 177
	"Pnet p C", // 178
	"Pnet f A", // 179
	"Pnet f B", // 180
	"Pnet f C", // 181
	"R.Chord A", // 182
	"R.Chord B", // 183
	"R.Chord C", // 184
	"'70s Piano A", // 185
	"'70s Piano B", // 186
	"'70s Piano C", // 187
	"'70s Lute A", // 188
	"'70s Lute B", // 189
	"'70s Lute C", // 190
	"Clav Pluck A", // 191
	"Clav Pluck B", // 192
	"Clav Pluck C", // 193
	"Ch.Clav A", // 194
	"Ch.Clav B", // 195
	"Ch.Clav C", // 196
	"Clav 1 A", // 197
	"Clav 1 B", // 198
	"Clav 1 C", // 199
	"Clav 2 A", // 200
	"Clav 2 B", // 201
	"Clav 2 C", // 202
	"Clav 3 p A", // 203
	"Clav 3 p B", // 204
	"Clav 3 p C", // 205
	"Clav 3 f A", // 206
	"Clav 3 f B", // 207
	"Clav 3 f C", // 208
	"Clav 4 p A", // 209
	"Clav 4 p B", // 210
	"Clav 4 p C", // 211
	"Clav 4 mf A", // 212
	"Clav 4 mf B", // 213
	"Clav 4 mf C", // 214
	"Clav 4 f A", // 215
	"Clav 4 f B", // 216
	"Clav 4 f C", // 217
	"Clav 5 p A", // 218
	"Clav 5 p B", // 219
	"Clav 5 p C", // 220
	"Clav 5 f A", // 221
	"Clav 5 f B", // 222
	"Clav 5 f C", // 223
	"Clav 6 p A", // 224
	"Clav 6 p B", // 225
	"Clav 6 p C", // 226
	"Clav 6 f A", // 227
	"Clav 6 f B", // 228
	"Clav 6 f C", // 229
	"Clav Mute 1A", // 230
	"Clav Mute 1B", // 231
	"Clav Mute 1C", // 232
	"Clav Mute 2A", // 233
	"Clav Mute 2B", // 234
	"Clav Mute 2C", // 235
	"Clav 7 A", // 236
	"Clav 7 B", // 237
	"Clav 7 C", // 238
	"Clav Attack", // 239
	"Tron Str A", // 240
	"Tron Str B", // 241
	"Tron Str C", // 242
	"Tron Vlns A", // 243
	"Tron Vlns B", // 244
	"Tron Vlns C", // 245
	"Tron Cello A", // 246
	"Tron Cello B", // 247
	"Tron Cello C", // 248
	"Tron Cho.1 A", // 249
	"Tron Cho.1 B", // 250
	"Tron Cho.1 C", // 251
	"Tron Cho.2 A", // 252
	"Tron Cho.2 B", // 253
	"Tron Cho.2 C", // 254
	"RecordNoise", // 255
}
