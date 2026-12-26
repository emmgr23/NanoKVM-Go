package netbird

import "context"

// RemoteAccess is a read-only summary of NetBird for Rigel's screen and
// companion app, in the words the screen already knows from Tailscale: state is
// "" (not installed or switched off), "Running", "NeedsLogin" or "Stopped".
func (s *Service) RemoteAccess(ctx context.Context) (state, ip, name string) {
	st := s.status(ctx)
	switch st.State {
	case "notInstalled", "installing", "stopped":
		return "", "", ""
	case "connected":
		state = "Running"
	case "notLogin", "authorizing":
		state = "NeedsLogin"
	default: // connecting, offline, error
		state = "Stopped"
	}
	return state, st.IP, st.Name
}
