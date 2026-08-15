all: genLogJSON genLogCBOR

genLogJSON: genLog.go
	go build -o genLogJSON genLog.go

# genLogCBOR is the same binary; select the CBOR (binary) encoder at
# runtime with: ./genLogCBOR -cbor
genLogCBOR: genLog.go
	go build -o genLogCBOR genLog.go

clean:
	rm -f genLogJSON genLogCBOR
