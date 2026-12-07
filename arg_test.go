package tagflag

import (
	"bytes"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/go-quicktest/qt"
)

func TestEqualZeroArgValue(t *testing.T) {
	a := arg{value: reflect.ValueOf(net.IP(nil))}
	qt.Check(t, qt.IsTrue(a.hasZeroValue()))
	b := arg{value: reflect.ValueOf(net.ParseIP("127.0.0.1"))}
	qt.Check(t, qt.IsFalse(b.hasZeroValue()))
}

func TestUsageShowsMeaningfulZeroDefaults(t *testing.T) {
	var flags struct {
		Seed    bool          `help:"Seed data"`
		Pex     bool          `help:"Enable PEX"`
		Count   int           `help:"Count"`
		Grace   time.Duration `help:"Grace period"`
		Size    Bytes         `help:"Size"`
		Name    string        `help:"Name"`
		Ip      net.IP        `help:"IP"`
		Path    *string       `help:"Path"`
		Tracker []string      `help:"Trackers"`
	}
	flags.Pex = true
	p, err := newParser(&flags)
	qt.Assert(t, qt.IsNil(err))
	var buf bytes.Buffer
	p.printUsage(&buf)
	lines := map[string]string{}
	for _, line := range strings.Split(buf.String(), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 0 && strings.HasPrefix(fields[0], "-") {
			lines[fields[0]] = line
		}
	}
	for _, name := range []string{"-seed", "-count", "-grace", "-size"} {
		qt.Check(t, qt.Matches(lines[name], `.*\(Default: (false|0|0s|0 B)\)$`), qt.Commentf("%s", name))
	}
	qt.Check(t, qt.StringContains(lines["-pex"], "(Default: true)"))
	for _, name := range []string{"-name", "-ip", "-path", "-tracker"} {
		qt.Check(t, qt.Not(qt.StringContains(lines[name], "Default")), qt.Commentf("%s", name))
	}
}
