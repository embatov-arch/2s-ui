package naive

import (
	"sync"
	"testing"

	"github.com/sagernet/sing/common/auth"
)

func TestUpdateUsers(t *testing.T) {
	n := &Inbound{}

	if err := n.UpdateUsers([]auth.User{
		{Username: "first", Password: "old"},
		{Username: "second", Password: "keep"},
	}); err != nil {
		t.Fatal(err)
	}

	if !n.verifyUser("first", "old") {
		t.Fatal("initial user rejected")
	}

	if err := n.UpdateUsers([]auth.User{
		{Username: "first", Password: "new"},
		{Username: "second", Password: "keep"},
		{Username: "third", Password: "added"},
	}); err != nil {
		t.Fatal(err)
	}

	if n.verifyUser("first", "old") {
		t.Fatal("old password still accepted")
	}

	if !n.verifyUser("first", "new") ||
		!n.verifyUser("second", "keep") ||
		!n.verifyUser("third", "added") {
		t.Fatal("valid user rejected")
	}

	if err := n.UpdateUsers([]auth.User{
		{Username: "second", Password: "keep"},
	}); err != nil {
		t.Fatal(err)
	}

	if n.verifyUser("first", "new") ||
		n.verifyUser("third", "added") {
		t.Fatal("removed user accepted")
	}

	if !n.verifyUser("second", "keep") {
		t.Fatal("unchanged user rejected")
	}

	if err := n.UpdateUsers(nil); err != nil {
		t.Fatal(err)
	}

	if n.verifyUser("second", "keep") ||
		n.verifyUser("", "") {
		t.Fatal("empty user list must deny access")
	}
}

func TestConcurrentUserUpdate(t *testing.T) {
	n := &Inbound{}

	if err := n.UpdateUsers([]auth.User{
		{Username: "stable", Password: "keep"},
	}); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup

	for i := 0; i < 8; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < 1000; j++ {
				if !n.verifyUser("stable", "keep") {
					t.Error("unchanged user rejected")
					return
				}
			}
		}()
	}

	for i := 0; i < 1000; i++ {
		users := []auth.User{
			{Username: "stable", Password: "keep"},
		}

		if i%2 == 0 {
			users = append(users, auth.User{
				Username: "temporary",
				Password: "test",
			})
		}

		if err := n.UpdateUsers(users); err != nil {
			t.Fatal(err)
		}
	}

	wg.Wait()
}
