package naive

import (
	"net"
	"testing"
	"time"

	"github.com/sagernet/sing/common/auth"
)

func TestRevocationAdmission(t *testing.T) {
	n := &Inbound{}

	n.UpdateUsers([]auth.User{
		{Username: "removed", Password: "old"},
		{Username: "stable", Password: "keep"},
	})

	removed, removedPeer := net.Pipe()
	defer removed.Close()
	defer removedPeer.Close()

	stable, stablePeer := net.Pipe()
	defer stable.Close()
	defer stablePeer.Close()

	_, ok := n.admitUserConnection(
		"removed", "old", removed,
	)
	if !ok {
		t.Fatal("initial user rejected")
	}

	stableSession, ok := n.admitUserConnection(
		"stable", "keep", stable,
	)
	if !ok {
		t.Fatal("stable user rejected")
	}

	defer n.releaseUserConnection(stableSession)

	n.UpdateUsers([]auth.User{
		{Username: "stable", Password: "keep"},
	})

	removedPeer.SetReadDeadline(
		time.Now().Add(time.Second),
	)

	var b [1]byte

	if _, err := removedPeer.Read(b[:]); err == nil {
		t.Fatal("revoked connection remained open")
	} else if timeout, ok := err.(net.Error); ok && timeout.Timeout() {
		t.Fatal("revoked connection was not closed")
	}

	late, latePeer := net.Pipe()
	defer late.Close()
	defer latePeer.Close()

	if _, ok := n.admitUserConnection(
		"removed", "old", late,
	); ok {
		t.Fatal("late connection escaped revocation")
	}

	stablePeer.SetReadDeadline(
		time.Now().Add(time.Second),
	)

	go func() {
		_, _ = stable.Write([]byte{42})
	}()

	if _, err := stablePeer.Read(b[:]); err != nil || b[0] != 42 {
		t.Fatal("unrelated connection interrupted", err)
	}

	n.UpdateUsers([]auth.User{
		{Username: "stable", Password: "rotated"},
	})

	if _, ok := n.admitUserConnection(
		"stable", "keep", late,
	); ok {
		t.Fatal("old password escaped rotation")
	}

	n.UpdateUsers(nil)

	if _, ok := n.admitUserConnection(
		"stable", "rotated", late,
	); ok {
		t.Fatal("empty table accepted a connection")
	}
}
