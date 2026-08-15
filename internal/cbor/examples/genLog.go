package main

import (
	"compress/zlib"
	"flag"
	"io"
	"log"
	"os"
	"time"

	"github.com/malivvan/zerolog"
)

var (
	outFile    = flag.String("out", "<stdout>", "Output File to which logs will be written to (WILL overwrite if already present).")
	numLogs    = flag.Int("num", 10, "Number of log messages to generate.")
	doCompress = flag.Bool("compress", false, "Enable inline compressed writer")
	useCBOR    = flag.Bool("cbor", false, "Use CBOR (binary) encoding instead of JSON")
)

func writeLog(fname string, count int, useCompress bool) {
	opFile := os.Stdout
	if fname != "<stdout>" {
		fil, _ := os.Create(fname)
		opFile = fil
		defer func() {
			if err := fil.Close(); err != nil {
				log.Fatal(err)
			}
		}()
	}

	var f io.WriteCloser = opFile
	if useCompress {
		f = zlib.NewWriter(f)
		defer func() {
			if err := f.Close(); err != nil {
				log.Fatal(err)
			}
		}()

	}

	zerolog.TimestampFunc = func() time.Time { return time.Now().Round(time.Second) }
	logger := zerolog.New(f)
	if *useCBOR {
		logger = logger.Encoder(zerolog.NewCBOREncoder())
	}
	log := logger.With().
		Timestamp().
		Logger()
	for i := 0; i < count; i++ {
		log.Error().
			Int("Fault", 41650+i).Msg("Some Message")
	}
}

func main() {
	flag.Parse()

	writeLog(*outFile, *numLogs, *doCompress)
}
