package terminalhost

import (
	"encoding/json"
	"errors"
	"net"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/confinement"
)

func TestAHostOfAnEarlierVersionIsNotAskedToConfine(t *testing.T) {
	application, earlierHost := net.Pipe()
	defer earlierHost.Close()
	go func() {
		var hello message
		_ = json.NewDecoder(earlierHost).Decode(&hello)
		_ = json.NewEncoder(earlierHost).Encode(message{Kind: kindWelcome, Version: protocolVersion})
	}()
	host, err := connect(application)
	if err != nil {
		t.Fatal(err)
	}
	defer application.Close()

	_, err = host.Spawn(Specification{Program: "agent", Confinement: &confinement.Confinement{}})

	if !errors.Is(err, errHostCannotConfine) {
		t.Fatalf("Spawn() error = %v, want %v", err, errHostCannotConfine)
	}
}

func TestAProcessThatCannotBeConfinedDoesNotStart(t *testing.T) {
	process, err := Local{}.Spawn(Specification{Program: "agent", Columns: 80, Rows: 24, Confinement: &confinement.Confinement{}})

	if err == nil {
		process.Close()
		t.Fatal("the process started without its sandbox")
	}
}
