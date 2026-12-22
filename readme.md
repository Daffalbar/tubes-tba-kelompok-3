# Tugas Proyek Teori Bahasa dan Automata
Pengenal token untuk subset bahasa C++ menggunakan multi-DFA, ditulis dengan Go.

## Anggota Kelompok 3
1. M. Daffa Aulia Albar (108072530028)
2. Davinda Khrisna Adyatma (108072530020)
3. Stefani Amelia Deviera (108072530009)

## Cara Menjalankan
```bash
go run . path/to/input.cpp
```

## Contoh
| File | Output |
|---|---|
| `test-case/acc.cpp` | `[VAR, ASSIGN, LPAREN, LPAREN, ID, ARITH_OP, INT_LIT, RPAREN, ARITH_OP, ID, RPAREN, SEMI]` |
| `test-case/example.cpp` | `[VAR, ASSIGN, LPAREN, ID, ARITH_OP, ID, ARITH_OP, ID, RPAREN, ARITH_OP, INT_LIT, SEMI]` |
| `test-case/rej.cpp` | `Syntax Error` |

## Daftar Token
| Token | Keterangan |
|---|---|
| VAR | Nama yang diikuti `=` |
| ID | Nama yang tidak diikuti `=` |
| INT_LIT | Bilangan bulat |
| ASSIGN | `=` |
| ARITH_OP | `+` `-` `*` `/` |
| LPAREN | `(` |
| RPAREN | `)` |
| SEMI | `;` |

## Struktur File
| File | Isi |
|---|---|
| `main.go` | Program utama |
| `splitter.go` | Pemecah kode menjadi kata |
| `dfa.go` | Multi-DFA |
| `DFA_TBA.pdf` | Rancangan STD |
| `RunCode.pdf` | Contoh hasil run |
| `test-case/` | File input |