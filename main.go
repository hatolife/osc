package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	arg "github.com/alexflint/go-arg"
)

type cliArgs struct {
	Host    string   `arg:"positional,required" help:"destination host or IP address"`
	Port    int      `arg:"positional,required" help:"destination UDP port"`
	Address string   `arg:"positional,required" help:"OSC address pattern, for example /avatar/parameters/Foo"`
	Types   string   `arg:"positional" help:"OSC type tag string, for example ifs. A leading comma is allowed."`
	Values  []string `arg:"positional" help:"argument values matching the type tag string"`

	Timeout time.Duration `arg:"--timeout" default:"5s" help:"UDP dial/write timeout"`
	Quiet   bool          `arg:"-q,--quiet" help:"do not print the sent message summary"`
}

func (cliArgs) Description() string {
	return "Send one OSC message over UDP. The positional syntax is compatible with oscsend: HOST PORT ADDRESS [TYPES ARGS...]"
}

func (cliArgs) Epilogue() string {
	return `Supported type tags: i int32, f float32, s string, b blob as text bytes, T true, F false, N nil, I impulse.

Examples:
  osc 127.0.0.1 9000 /chatbox/input s "hello"
  osc localhost 9000 /avatar/parameters/Enabled T
  osc localhost 9000 /avatar/parameters/Scale f 0.75
  osc localhost 9000 /example ifs 12 3.5 text`
}

func main() {
	var args cliArgs
	arg.MustParse(&args)

	if err := run(args); err != nil {
		fmt.Fprintln(os.Stderr, "osc:", err)
		os.Exit(1)
	}
}

func run(args cliArgs) error {
	if args.Port < 1 || args.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	if !strings.HasPrefix(args.Address, "/") {
		return fmt.Errorf("OSC address must start with /")
	}

	types := strings.TrimPrefix(args.Types, ",")
	packet, err := buildMessage(args.Address, types, args.Values)
	if err != nil {
		return err
	}

	conn, err := net.DialTimeout("udp", net.JoinHostPort(args.Host, strconv.Itoa(args.Port)), args.Timeout)
	if err != nil {
		return err
	}
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(args.Timeout)); err != nil {
		return err
	}
	if _, err := conn.Write(packet); err != nil {
		return err
	}

	if !args.Quiet {
		fmt.Printf("sent %s %s to %s:%d\n", args.Address, printableTypes(types), args.Host, args.Port)
	}
	return nil
}

func buildMessage(address string, types string, values []string) ([]byte, error) {
	valueTypes := countValueTypes(types)
	if len(values) != valueTypes {
		return nil, fmt.Errorf("type tag string requires %d value(s), got %d", valueTypes, len(values))
	}

	var buf bytes.Buffer
	writeOSCString(&buf, address)
	writeOSCString(&buf, ","+types)

	valueIndex := 0
	for _, typ := range types {
		switch typ {
		case 'i':
			v, err := strconv.ParseInt(values[valueIndex], 10, 32)
			if err != nil {
				return nil, fmt.Errorf("invalid int32 value %q", values[valueIndex])
			}
			binary.Write(&buf, binary.BigEndian, int32(v))
			valueIndex++
		case 'f':
			v, err := strconv.ParseFloat(values[valueIndex], 32)
			if err != nil {
				return nil, fmt.Errorf("invalid float32 value %q", values[valueIndex])
			}
			binary.Write(&buf, binary.BigEndian, math.Float32bits(float32(v)))
			valueIndex++
		case 's':
			writeOSCString(&buf, values[valueIndex])
			valueIndex++
		case 'b':
			blob := []byte(values[valueIndex])
			binary.Write(&buf, binary.BigEndian, int32(len(blob)))
			buf.Write(blob)
			writePadding(&buf)
			valueIndex++
		case 'T', 'F', 'N', 'I':
		default:
			return nil, fmt.Errorf("unsupported OSC type tag %q", string(typ))
		}
	}

	return buf.Bytes(), nil
}

func countValueTypes(types string) int {
	count := 0
	for _, typ := range types {
		switch typ {
		case 'T', 'F', 'N', 'I':
		default:
			count++
		}
	}
	return count
}

func writeOSCString(buf *bytes.Buffer, value string) {
	buf.WriteString(value)
	buf.WriteByte(0)
	writePadding(buf)
}

func writePadding(buf *bytes.Buffer) {
	for buf.Len()%4 != 0 {
		buf.WriteByte(0)
	}
}

func printableTypes(types string) string {
	if types == "" {
		return "(no arguments)"
	}
	return "," + types
}
