package system

import (
	"testing"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/songzhibin97/gkit/cache/local_cache"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestUserServiceSsoTicketCreateAndConsumeOnce(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open memory db failed: %v", err)
	}
	if err := db.AutoMigrate(
		&system.SysUser{},
		&system.SysAuthority{},
		&system.SysUserAuthority{},
		&system.SysBaseMenu{},
		&system.SysBaseMenuParameter{},
		&system.SysAuthorityMenu{},
	); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}

	oldDB := global.GVA_DB
	oldLog := global.GVA_LOG
	oldCache := global.BlackCache
	global.GVA_DB = db
	global.GVA_LOG = zap.NewNop()
	global.BlackCache = local_cache.NewCache(local_cache.SetDefaultExpire(time.Minute))
	t.Cleanup(func() {
		global.GVA_DB = oldDB
		global.GVA_LOG = oldLog
		global.BlackCache = oldCache
	})

	role := system.SysAuthority{AuthorityId: 888, AuthorityName: "管理员", DefaultRouter: "dashboard"}
	if err := db.Create(&role).Error; err != nil {
		t.Fatalf("create authority failed: %v", err)
	}

	userUUID := uuid.New()
	activeUser := system.SysUser{
		UUID:        userUUID,
		Username:    "harness_sso_admin",
		NickName:    "测试管理员",
		AuthorityId: 888,
		Enable:      1,
	}
	if err := db.Create(&activeUser).Error; err != nil {
		t.Fatalf("create user failed: %v", err)
	}

	svc := &UserService{}

	ticket, expiresAt, err := svc.CreateSsoTicket(userUUID, "mock-source-jwt")
	if err != nil {
		t.Fatalf("CreateSsoTicket failed: %v", err)
	}
	if len(ticket) != 64 || expiresAt <= 0 {
		t.Fatalf("unexpected ticket=%q expiresAt=%d", ticket, expiresAt)
	}

	// 第一次消费成功
	gotUser, gotToken, err := svc.ConsumeSsoTicket(ticket)
	if err != nil {
		t.Fatalf("ConsumeSsoTicket failed: %v", err)
	}
	if gotUser.UUID != userUUID || gotUser.Username != "harness_sso_admin" || gotToken != "mock-source-jwt" {
		t.Fatalf("unexpected result user=%+v token=%q", gotUser, gotToken)
	}

	// 第二次消费应失败（防重放，用完即焚）
	if _, _, err := svc.ConsumeSsoTicket(ticket); err == nil {
		t.Fatalf("expected second ConsumeSsoTicket to fail")
	}

	// 禁用用户应拒绝免登
	disabledUUID := uuid.New()
	disabledUser := system.SysUser{
		UUID:        disabledUUID,
		Username:    "disabled_user",
		NickName:    "禁用账号",
		AuthorityId: 888,
		Enable:      2,
	}
	if err := db.Create(&disabledUser).Error; err != nil {
		t.Fatalf("create disabled user failed: %v", err)
	}
	disabledTicket, _, err := svc.CreateSsoTicket(disabledUUID, "mock-disabled-jwt")
	if err != nil {
		t.Fatalf("CreateSsoTicket for disabled user failed: %v", err)
	}
	if _, _, err := svc.ConsumeSsoTicket(disabledTicket); err == nil {
		t.Fatalf("expected ConsumeSsoTicket to reject disabled user")
	}

	// install_handoff 场景：15 分钟有效期、仅限 harness 通道、源 token 进黑名单后自动失效
	before := time.Now()
	handoffTicket, handoffExpiresAt, err := svc.CreateSsoTicketWithScene(userUUID, "web-src-jwt-1", SsoTicketSceneInstallHandoff)
	if err != nil {
		t.Fatalf("CreateSsoTicketWithScene failed: %v", err)
	}
	remaining := time.Until(time.UnixMilli(handoffExpiresAt))
	if remaining < 14*time.Minute || remaining > 16*time.Minute || handoffExpiresAt <= before.Add(14*time.Minute).UnixMilli() {
		t.Fatalf("expected ~15m TTL for install_handoff, got remaining=%v", remaining)
	}
	if _, _, err := svc.ConsumeSsoTicketForClient(handoffTicket, utils.LoginClientWeb); err == nil {
		t.Fatalf("expected install_handoff ticket to reject web channel")
	}

	handoffTicket2, _, err := svc.CreateSsoTicketWithScene(userUUID, "web-src-jwt-2", SsoTicketSceneInstallHandoff)
	if err != nil {
		t.Fatalf("CreateSsoTicketWithScene(2) failed: %v", err)
	}
	gotUser2, _, err := svc.ConsumeSsoTicketForClient(handoffTicket2, utils.LoginClientHarness)
	if err != nil || gotUser2.UUID != userUUID {
		t.Fatalf("expected install_handoff ticket to succeed on harness channel, user=%+v err=%v", gotUser2, err)
	}

	handoffTicket3, _, err := svc.CreateSsoTicketWithScene(userUUID, "revoked-web-jwt", SsoTicketSceneInstallHandoff)
	if err != nil {
		t.Fatalf("CreateSsoTicketWithScene(3) failed: %v", err)
	}
	global.BlackCache.Set("revoked-web-jwt", struct{}{}, time.Hour)
	if _, _, err := svc.ConsumeSsoTicketForClient(handoffTicket3, utils.LoginClientHarness); err == nil {
		t.Fatalf("expected install_handoff ticket to fail when source web token is blacklisted")
	}
}
