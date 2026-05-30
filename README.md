# mhtools

Go port of **mhtools**

<https://github.com/codestation/mhtools>

WARNING: May not working as intended, use at your own risk.
Extract PMO model / bone / texture are fine.

## Build

```bash
go build -o mhtools
```

Requires Go 1.26.3 or later.

## Install

```sh
go install
```

## Install with mise

```sh
mise trust
mise run install
```

## Usage

```
mhtools --extract <path to xxxx.bin> <decoder number>
mhtools --rebuild <path to project folder> <encoder number>
mhtools --decrypt <path to xxxx.bin>
mhtools --encrypt <path to xxxx.bin>
mhtools --dec-ext <path to xxxx.bin> <decoder number>
mhtools --reb-enc <path to project folder> <encoder number>
mhtools --gen-index <data.bin>
mhtools --dec-all <data.bin> <path to output folder>
mhtools --create-patch <xxxx.bin.enc> [ ... <xxxx.bin.enc>] <output_file>
mhtools --decrypt-quest <mxxxxx.mib>
mhtools --encrypt-quest <mxxxxx.mib>
mhtools --extract-quests <xxxxxx.bin>
mhtools --update-sha1 <mxxxxx.mib>
mhtools --decrypt-save <xxxxx.bin>
mhtools --encrypt-save <xxxxx.bin>
mhtools --decrypt-kirk <xxxxx.bin>
mhtools --encrypt-kirk <xxxxx.bin>
```

### Decoder / Encoder numbers

| Number | Description                                                                |
| ------ | -------------------------------------------------------------------------- |
| 1      | `0017`, `2813-2818` (newer data.bin); `0016`, `4757-4759` (older data.bin) |
| 2      | `5311-5323`                                                                |
| 3      | `4202-4204` (newer); `5370-5373` (older)                                   |
| 4      | `3973-3987`                                                                |
| 5      | TMH image container                                                        |
| 6      | PAK archive                                                                |
| 7      | MIB quest files (`2819-3972` newer, older data.bin)                        |

### Examples

Extract string tables from a binary file:

```bash
mhtools --extract 0017.bin 1
```

Rebuild a binary file from extracted tables:

```bash
mhtools --rebuild /home/user/0017 1
```

Decrypt all files from a data container:

```bash
mhtools --dec-all /home/user/data.bin output_dir
```

Decrypt and extract in one step:

```bash
mhtools --dec-ext 0017.bin.enc 1
```

Rebuild and encrypt:

```bash
mhtools --reb-enc /home/user/0017 1
```

Extract images from a TMH container:

```bash
mhtools --extract container.tmh 5
```

Repack images into a TMH container:

```bash
mhtools --rebuild /home/user/unpacked_container_dir 5
```

Unpack a PAK file:

```bash
mhtools --extract file.pak 6
```

Create a patch file:

```bash
mhtools --create-patch 0017.bin.enc 2813.bin.enc MHP3RD_DATA.BIN
```

## Package structure

```
mhtools/
├── main.go                     # CLI entry point (package main)
├── internal/mhtools/           # Internal packages (not importable outside the module)
│   ├── base/                   # Interfaces, utilities, helpers
│   │   ├── decoder.go          # Decoder interface
│   │   ├── encoder.go          # Encoder interface
│   │   ├── helperdec.go        # Null-terminated string reader
│   │   ├── helperenc.go        # Line-based string reader + BOM check
│   │   ├── mhutils.go          # Little-endian I/O, hex dump, offset helpers
│   │   └── patchbuilder.go     # Patch file creation
│   ├── keys/                   # Game-specific cipher keys
│   │   ├── datakeys.go         # Data decryption table + seeds
│   │   ├── gamekeys.go         # KIRK game key
│   │   ├── questkeys.go        # Quest cipher seeds + SHA-1 key
│   │   └── savedatakeys.go     # Savedata decryption table + seeds
│   ├── crypt/                  # Encryption/decryption engines
│   │   ├── decryptutils.go     # Shared LCG + table substitution
│   │   ├── decrypter.go        # Data file decryption
│   │   ├── encrypter.go        # Data file encryption
│   │   ├── kirkcypher.go       # KIRK engine savedata wrapper
│   │   ├── questcypher.go      # Quest .mib cipher
│   │   └── savedatacypher.go   # Savedata cipher
│   ├── dec/                    # Extraction plugins (bin → text)
│   │   ├── extractplugina.go   # 0016/0017/475x format
│   │   ├── extractpluginb.go   # 53xx format
│   │   ├── extractpluginc.go   # 537x format
│   │   ├── extractplugind.go   # TMH image container
│   │   └── extractplugine.go   # PAK archive
│   ├── enc/                    # Rebuild plugins (text → bin)
│   │   ├── rebuildplugina.go   # 0016/0017/475x format
│   │   ├── rebuildpluginb.go   # 53xx format
│   │   ├── rebuildpluginc.go   # 537x format
│   │   ├── rebuildplugind.go   # TMH image container
│   │   └── rebuildplugine.go   # PAK archive
│   ├── img/                    # GIM texture format
│   │   └── gim.go              # GIM load/save/RGB conversion
│   └── jpcsp/crypto/           # PSP KIRK crypto engine (from Jpcsp)
│       ├── aes128.go           # AES-128-CBC + CMAC
│       ├── sha1.go             # SHA-1 wrapper
│       ├── ecdsa.go            # PSP secp160r1 ECDSA
│       └── cryptoengine.go     # KIRK commands + SD/BB contexts
```

## License

Read LICENSE file.
