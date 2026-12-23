'use strict';
/* theme.js 首屏主题与视图模式预热（AGY风格UI）：
 * 由 index.html 的 <head> 同步加载（早于样式表），避免首帧闪烁与手机桌面模式缩放异常。
 */
(function () {
  var saved = 'auto';
  try {
    saved = localStorage.getItem('wb2api.theme') || 'auto';
  } catch (e) {
    /* 隐私模式或禁用存储：退回跟随系统 */
  }
  var eff = saved === 'auto'
    ? (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light')
    : saved;
  var el = document.documentElement;
  el.setAttribute('data-theme', eff);

  try {
    var rawW = window.innerWidth || el.clientWidth || 1024;
    var sw = Math.min(window.screen && window.screen.width || 9999, window.screen && window.screen.height || 9999);
    var coarse = Boolean(window.matchMedia && (window.matchMedia('(pointer: coarse)').matches || window.matchMedia('(any-pointer: coarse)').matches));
    var fine = Boolean(window.matchMedia && window.matchMedia('(pointer: fine)').matches);
    var ua = /Android|iPhone|iPod|Mobile|HarmonyOS|MicroMessenger/i.test((navigator && navigator.userAgent) || '');
    var isPhone = ua || (coarse && !fine && (sw <= 600 || rawW <= 1080));
    var vMode = '';
    var dMode = '';
    try {
      vMode = localStorage.getItem('wb2api.view') || '';
      dMode = localStorage.getItem('wb2api.mobDensity') || '';
    } catch (e2) {}
    var view = vMode === 'mobile' ? 'mobile' : vMode === 'desktop' ? 'desktop' : ((rawW <= 768 || isPhone) ? 'mobile' : 'desktop');
    el.setAttribute('data-view', view);
    el.setAttribute('data-mob-density', dMode === 'full' ? 'full' : 'lite');
    if (view === 'mobile' && rawW > 768 && isPhone) {
      var targetW = sw >= 320 && sw <= 480 ? sw : 390;
      var z = Math.min(2.65, Math.max(1.35, Math.round((rawW / targetW) * 1000) / 1000));
      el.style.zoom = String(z);
      el.setAttribute('data-desktop-site', '1');
    }
  } catch (e3) {
    el.setAttribute('data-view', 'desktop');
  }
})();
