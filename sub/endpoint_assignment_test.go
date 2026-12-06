package sub

import (
	"encoding/json"
	"github.com/shenaba/2s-ui/database/model"
	"testing"
)

func TestAssignedEndpointUsesExistingGenerator(t *testing.T) {
	ep := &model.Endpoint{Id: 7, Type: "masque-server", Tag: "vpn", OutJson: json.RawMessage(`{"type":"masque-client","tag":"vpn","server":"example.com","server_port":443}`)}
	out, tags, _, err := (&JsonService{}).getOutbounds(json.RawMessage(`{"masque-server":{"username":"alice","password":"secret"}}`), nil, "", ep)
	if err != nil || len(*out) != 1 || len(*tags) != 1 || (*out)[0]["username"] != "alice" || (*out)[0]["password"] != "secret" {
		t.Fatalf("endpoint not assembled: %v", err)
	}
	if _, ok := (*out)[0]["users"]; ok {
		t.Fatal("server users in client configuration")
	}
}
