# PDF to Images

## Build

```sh
unzip vendor.zip
go build -mod=vendor
```

## Usage

```sh
# -i <input file>
# -f <first page>
# -l <last page>
./pdf2img -i input.pdf -f 12 -l 20
```
