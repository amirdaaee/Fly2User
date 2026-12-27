package v2ray_test

import (
	"testing"

	"github.com/anonopiran/Fly2User/internal/config"
	"github.com/anonopiran/Fly2User/internal/v2ray"
	proxyXray "github.com/xtls/xray-core/app/proxyman/command"
	vlessXray "github.com/xtls/xray-core/proxy/vless"
)

func TestXrayVlessFlow(t *testing.T) {
	usr := &v2ray.UserType{Email: "user@example.com", Secret: "00000000-0000-4000-8000-000000000000"}
	tests := map[config.ProtocolEnumType]string{
		config.VLESS_PROTO:        "",
		config.VLESS_VISION_PROTO: "xtls-rprx-vision",
	}
	for proto, flow := range tests {
		t.Run(string(proto), func(t *testing.T) {
			req, err := (&v2ray.XrayServer{}).NewAddUserReq(&config.InboundConfigType{Tag: "in", Proto: proto}, usr)
			if err != nil {
				t.Fatal(err)
			}
			op, err := req.(*proxyXray.AlterInboundRequest).Operation.GetInstance()
			if err != nil {
				t.Fatal(err)
			}
			acc, err := op.(*proxyXray.AddUserOperation).User.Account.GetInstance()
			if err != nil {
				t.Fatal(err)
			}
			if got := acc.(*vlessXray.Account); got.Flow != flow || got.Id != usr.Secret {
				t.Errorf("got id %q flow %q, want id %q flow %q", got.Id, got.Flow, usr.Secret, flow)
			}
		})
	}
}

func TestV2flyRejectsVision(t *testing.T) {
	usr := &v2ray.UserType{Email: "user@example.com", Secret: "00000000-0000-4000-8000-000000000000"}
	if _, err := (&v2ray.V2flyServer{}).NewAddUserReq(&config.InboundConfigType{Tag: "in", Proto: config.VLESS_VISION_PROTO}, usr); err != v2ray.ErrUnknownInboundProto {
		t.Errorf("got %v, want %v", err, v2ray.ErrUnknownInboundProto)
	}
}
