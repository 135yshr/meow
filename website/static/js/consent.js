// Cookie consent for Google Analytics (gtag.js).
//
// Nothing is sent to Google until the visitor accepts: gtag.js is only
// loaded after consent, so there are no cookieless pings
// either. Consent covers analytics only; the advertising signals stay denied.
// The measurement ID comes from this script tag's data-ga-id attribute.
(function () {
  'use strict';

  var STORAGE_KEY = 'meow_consent';
  // A grant lapses after about 13 months, and the visitor is asked again. A
  // denial cookie lasts longer (400 days, the most browsers keep), so a
  // denial always outlives any grant made before it.
  var GRANT_DAYS = 390;
  var DENIAL_SECONDS = 400 * 24 * 60 * 60;
  var script = document.currentScript;
  var gaID = script && script.getAttribute('data-ga-id');

  window.dataLayer = window.dataLayer || [];
  function gtag() { dataLayer.push(arguments); }
  window.gtag = gtag;

  gtag('consent', 'default', {
    ad_storage: 'denied',
    ad_user_data: 'denied',
    ad_personalization: 'denied',
    analytics_storage: 'denied'
  });

  var loaded = false;
  function loadAnalytics() {
    if (loaded || !gaID) return;
    loaded = true;
    gtag('js', new Date());
    gtag('config', gaID);
    var s = document.createElement('script');
    s.async = true;
    s.src = 'https://www.googletagmanager.com/gtag/js?id=' + encodeURIComponent(gaID);
    document.head.appendChild(s);
  }

  // Google Analytics' own cookies (_ga, _ga_<stream>), removed when consent
  // is withdrawn. They are set on the site's registrable domain, so each
  // parent domain of this host is tried.
  function clearAnalyticsCookies() {
    var parts = location.hostname.split('.');
    var domains = [''];
    for (var i = 0; i < parts.length - 1; i++) {
      domains.push('; domain=.' + parts.slice(i).join('.'));
    }
    document.cookie.split(';').forEach(function (c) {
      var name = c.split('=')[0].trim();
      if (name !== '_ga' && name.indexOf('_ga_') !== 0) return;
      domains.forEach(function (d) {
        document.cookie = name + '=; expires=Thu, 01 Jan 1970 00:00:00 GMT; path=/' + d;
      });
    });
  }

  // A denial is also kept in a first-party cookie, so it still wins over an
  // earlier grant when local storage cannot be written.
  function deniedByCookie() {
    return document.cookie.split(';').some(function (c) {
      return c.trim() === STORAGE_KEY + '=denied';
    });
  }

  function recordDenial() {
    try { localStorage.setItem(STORAGE_KEY, 'denied'); } catch (e) { /* ignore */ }
    try { if (localStorage.getItem(STORAGE_KEY) !== 'denied') localStorage.removeItem(STORAGE_KEY); } catch (e) { /* ignore */ }
    document.cookie = STORAGE_KEY + '=denied; max-age=' + DENIAL_SECONDS + '; path=/; SameSite=Lax';
  }

  function grant() {
    gtag('consent', 'update', { analytics_storage: 'granted' });
    loadAnalytics();
  }

  // With Do Not Track on, nothing is loaded and the visitor is never asked.
  // Turning it on after accepting withdraws consent: the cookies go too.
  var dnt = navigator.doNotTrack === '1' || window.doNotTrack === '1';
  if (dnt) {
    recordDenial();
    clearAnalyticsCookies();
    return;
  }

  // The stored choice: 'denied', 'granted:<time it was given>', or nothing.
  // A grant without a time (from an earlier version of this script) or older
  // than GRANT_DAYS counts as no choice, so the visitor is asked again.
  function readChoice() {
    var raw = null;
    try { raw = localStorage.getItem(STORAGE_KEY); } catch (e) { /* ignore */ }
    if (raw === 'denied') return 'denied';
    var m = /^granted:(\d+)$/.exec(raw || '');
    if (m && Date.now() - Number(m[1]) < GRANT_DAYS * 24 * 60 * 60 * 1000) return 'granted';
    return null;
  }

  var stored = readChoice();
  if (deniedByCookie()) {
    // Each visit writes the denial to storage again and renews the cookie, so
    // an old grant cannot outlive the cookie once storage works again.
    stored = 'denied';
    recordDenial();
  }
  if (stored === 'granted') {
    grant();
  } else {
    // Without a grant there should be no analytics cookies; one left by a
    // page that was still running when consent was withdrawn goes now.
    clearAnalyticsCookies();
  }

  // Store a choice and act on it, together.
  function choose(value) {
    if (value === 'granted') {
      try { localStorage.setItem(STORAGE_KEY, 'granted:' + Date.now()); } catch (e) { /* ignore */ }
      document.cookie = STORAGE_KEY + '=; max-age=0; path=/; SameSite=Lax';
      grant();
      return;
    }
    recordDenial();
    gtag('consent', 'update', { analytics_storage: 'denied' });
    clearAnalyticsCookies();
    // A tag that is already running keeps running until the page is left;
    // reload so that nothing more is measured on this page. The next load
    // honours the denial whether storage or only the cookie recorded it.
    if (loaded) location.reload();
  }

  function banner() { return document.getElementById('meow-consent-banner'); }

  function openBanner() {
    var b = banner();
    if (!b) return;
    b.hidden = false;
    var accept = document.getElementById('meow-consent-accept');
    if (accept) accept.focus();
  }

  function wire() {
    var b = banner();
    var accept = document.getElementById('meow-consent-accept');
    var reject = document.getElementById('meow-consent-reject');
    if (b && accept && reject) {
      accept.addEventListener('click', function () { b.hidden = true; choose('granted'); });
      reject.addEventListener('click', function () { b.hidden = true; choose('denied'); });
    }
    // "Cookie settings" in the footer reopens the choice on every page, so it
    // can be withdrawn as easily as it was given.
    var settings = document.getElementById('meow-consent-settings');
    if (settings) {
      settings.hidden = false;
      settings.addEventListener('click', openBanner);
    }
    // Ask only when there is no choice yet.
    if (stored === null && b) {
      b.hidden = false;
    }
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', wire);
  } else {
    wire();
  }
})();
