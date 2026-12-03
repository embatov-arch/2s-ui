package naive

import (
	"context"
	"net"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/transport/v2rayhttp"
	"github.com/sagernet/sing/common/auth"
	N "github.com/sagernet/sing/common/network"
)

type userConnection struct {
	username string
	conn     net.Conn
}

// Replace credentials and revoke removed users without
// restarting the listener.
func (n *Inbound) UpdateUsers(users []auth.User) error {
	next := auth.NewAuthenticator(users)

	keep := make(map[string]struct{}, len(users))
	for _, user := range users {
		keep[user.Username] = struct{}{}
	}

	n.authAccess.Lock()
	n.authenticator = next

	var revoked []*userConnection

	for session := range n.activeUsers {
		if _, ok := keep[session.username]; !ok {
			revoked = append(revoked, session)
			delete(n.activeUsers, session)
		}
	}

	n.authAccess.Unlock()

	// Never close a connection while holding the auth lock.
	for _, session := range revoked {
		_ = session.conn.Close()
	}

	return nil
}

func (n *Inbound) verifyUser(username, password string) bool {
	n.authAccess.RLock()
	defer n.authAccess.RUnlock()

	return n.authenticator != nil &&
		n.authenticator.Verify(username, password)
}

// Verify again and register atomically before routing.
// An authentication that raced with revocation cannot
// escape the updated user table.
func (n *Inbound) admitUserConnection(
	username, password string,
	conn net.Conn,
) (*userConnection, bool) {
	n.authAccess.Lock()
	defer n.authAccess.Unlock()

	if n.authenticator == nil ||
		!n.authenticator.Verify(username, password) {
		return nil, false
	}

	if n.activeUsers == nil {
		n.activeUsers = make(map[*userConnection]struct{})
	}

	session := &userConnection{
		username: username,
		conn:     conn,
	}

	n.activeUsers[session] = struct{}{}
	return session, true
}

func (n *Inbound) releaseUserConnection(session *userConnection) {
	n.authAccess.Lock()
	delete(n.activeUsers, session)
	n.authAccess.Unlock()
}

func (n *Inbound) routeUserConnection(
	ctx context.Context,
	waitForClose bool,
	conn net.Conn,
	username, password string,
	metadata adapter.InboundContext,
) {
	if !waitForClose {
		session, ok := n.admitUserConnection(
			username, password, conn,
		)
		if !ok {
			_ = conn.Close()
			return
		}

		n.router.RouteConnectionEx(
			ctx, conn, metadata,
			N.OnceClose(func(error) {
				n.releaseUserConnection(session)
			}),
		)

		return
	}

	wrapper := v2rayhttp.NewHTTP2Wrapper(conn)

	session, ok := n.admitUserConnection(
		username, password, wrapper,
	)

	if !ok {
		_ = wrapper.Close()
		return
	}

	defer n.releaseUserConnection(session)

	done := make(chan struct{})

	n.router.RouteConnectionEx(
		ctx, wrapper, metadata,
		N.OnceClose(func(error) {
			close(done)
		}),
	)

	<-done
	wrapper.CloseWrapper()
}
