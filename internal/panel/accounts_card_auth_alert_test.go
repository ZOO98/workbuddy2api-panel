package panel

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestAccountCardsShowRenewDeadAndAuthAlertBar 验证 AGY 账号卡片与顶部鉴权异常提醒条：
// 1. renew_dead 账号不再落回绿标「可用」，而是显示「续期失效」+「不可续期 · revoked」告警行及详情；
// 2. session_dead 账号显示「待重登」+「疑似登录失效」告警行；
// 3. 正常账号零视觉噪声（无 acc-card-alert / has-auth-warn）；
// 4. 顶部 #accAuthAlertBar 与 #sPoolAlertBadge 在有异常时亮起、全正常时隐藏。
func TestAccountCardsShowRenewDeadAndAuthAlertBar(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed; account card auth alert test skipped")
	}
	script := `const fs = require('fs'), vm = require('vm');
const src = fs.readFileSync(process.argv[2], 'utf8');
const s1 = src.indexOf('const ACC_STATES = [');
const e1 = src.indexOf('function syncStateFilter() {');
const s2 = src.indexOf('const AUTH_ALERT_STATES = [');
const e2 = src.indexOf('async function setAccountScheduleMode(');
if (s1 < 0 || e1 < 0 || s2 < 0 || e2 < 0) throw new Error('card/alert blocks not found');

const els = {};
const mkEl = k => (els[k] = els[k] || {
  textContent: '', value: '', innerHTML: '', title: '', hidden: false,
  dataset: {},
  addEventListener: () => {},
  querySelectorAll: () => [],
});
const stubs = {
  $: mkEl,
  prefGet: () => '',
  prefSet: () => {},
  esc: x => String(x == null ? '' : x),
  remarkName: (uid, name) => name,
  accountPlanMeta: () => ['t-free', 'Free'],
  accountCreditTier: () => 'tier-blue',
  accountProxyHTML: () => '-',
  accExpandedUids: new Set(),
  ago: () => '1小时前',
  dur: () => '5m',
  formatTokenCount: () => '1.2k',
  pkExpiryText: () => '6天',
  lastAccountsList: [],
  accRealmFilter: 'all',
  renderAccounts: () => {},
};
vm.createContext(stubs);
vm.runInContext(
  src.slice(s1, e1) + '\n' + src.slice(s2, e2) +
  '\nthis.runCards = renderAccountCards; this.runAlerts = renderAccountAuthAlerts;',
  stubs
);

const okAcct = { uid: 'ok-1', nickname: '正常号', realm: 'cn', auth_state: 'ok', credits: 1000, credits_total: 2000 };
const renewAcct = {
  uid: 'rd-1', nickname: '亲缘', realm: 'cn', auth_state: 'renew_dead',
  renew_dead: true, renew_dead_kind: 'revoked',
  access_expires: new Date(Date.now() + 6 * 86400 * 1000).toISOString(),
  credits: 3536, credits_total: 6550,
};
const sessAcct = {
  uid: 'sd-1', nickname: '掉线号', realm: 'global', auth_state: 'session_dead',
  credits: 900, credits_total: 1200,
};

stubs.runCards([okAcct]);
const okCard = mkEl('accCards').innerHTML;
stubs.runAlerts([okAcct]);
const okAlertHidden = mkEl('accAuthAlertBar').hidden;
const okBadgeHidden = mkEl('sPoolAlertBadge').hidden;
const okSubHidden = mkEl('sPoolSub').hidden;

stubs.runCards([renewAcct, sessAcct]);
const warnCards = mkEl('accCards').innerHTML;
stubs.runAlerts([okAcct, renewAcct, sessAcct]);
const warnBarHtml = mkEl('accAuthAlertBar').innerHTML;
const warnBarHidden = mkEl('accAuthAlertBar').hidden;
const warnBadgeText = mkEl('sPoolAlertBadge').textContent;
const warnBadgeHidden = mkEl('sPoolAlertBadge').hidden;
const warnSubHidden = mkEl('sPoolSub').hidden;

process.stdout.write(JSON.stringify({
  okCard, okAlertHidden, okBadgeHidden, okSubHidden,
  warnCards, warnBarHtml, warnBarHidden, warnBadgeText, warnBadgeHidden, warnSubHidden,
}));`

	f, err := os.CreateTemp(t.TempDir(), "card-auth-alert-*.cjs")
	if err != nil {
		t.Fatalf("temp file: %v", err)
	}
	if _, err := f.WriteString(script); err != nil {
		t.Fatalf("write script: %v", err)
	}
	f.Close()

	raw, err := exec.Command(node, f.Name(), "app.js").CombinedOutput()
	if err != nil {
		t.Fatalf("node failed: %v\n%s", err, raw)
	}
	var got struct {
		OkCard          string `json:"okCard"`
		OkAlertHidden   bool   `json:"okAlertHidden"`
		OkBadgeHidden   bool   `json:"okBadgeHidden"`
		OkSubHidden     bool   `json:"okSubHidden"`
		WarnCards       string `json:"warnCards"`
		WarnBarHtml     string `json:"warnBarHtml"`
		WarnBarHidden   bool   `json:"warnBarHidden"`
		WarnBadgeText   string `json:"warnBadgeText"`
		WarnBadgeHidden bool   `json:"warnBadgeHidden"`
		WarnSubHidden   bool   `json:"warnSubHidden"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("bad json: %v\n%s", err, raw)
	}
	if !strings.Contains(got.OkCard, `acc-mark ok"><i></i>可用`) {
		t.Errorf("正常账号应显示绿标「可用」，实际: %s", got.OkCard)
	}
	if strings.Contains(got.OkCard, "acc-card-alert") || strings.Contains(got.OkCard, "has-auth-warn") {
		t.Errorf("正常账号不应出现异常提示样式，实际: %s", got.OkCard)
	}
	if !got.OkAlertHidden || !got.OkBadgeHidden || got.OkSubHidden {
		t.Errorf("无异常账号时顶部告警条/徽章应隐藏且副标题显示，实际 alertHidden=%v badgeHidden=%v subHidden=%v",
			got.OkAlertHidden, got.OkBadgeHidden, got.OkSubHidden)
	}
	for _, want := range []string{
		`has-auth-warn`,
		`acc-mark bad"><i></i>续期失效`,
		`不可续期 · revoked`,
		`6天后断服务，需重登`,
		`acc-mark bad"><i></i>待重登`,
		`疑似登录失效`,
	} {
		if !strings.Contains(got.WarnCards, want) {
			t.Errorf("异常账号卡片缺少 %q\n实际 HTML: %s", want, got.WarnCards)
		}
	}
	if got.WarnBarHidden || got.WarnBadgeHidden || !got.WarnSubHidden {
		t.Errorf("存在异常账号时顶部告警条与徽章应显示，实际 barHidden=%v badgeHidden=%v subHidden=%v",
			got.WarnBarHidden, got.WarnBadgeHidden, got.WarnSubHidden)
	}
	if got.WarnBadgeText != "2 账号异常" {
		t.Errorf("顶部徽章文案 = %q，期望 \"2 账号异常\"", got.WarnBadgeText)
	}
	for _, want := range []string{`data-auth-filter="renew_dead"`, `续期失效 1`, `data-auth-filter="session_dead"`, `疑似登录失效 1`, `亲缘`} {
		if !strings.Contains(got.WarnBarHtml, want) {
			t.Errorf("顶部告警条缺少 %q\n实际: %s", want, got.WarnBarHtml)
		}
	}
}
