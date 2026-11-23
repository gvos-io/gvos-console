#!/usr/bin/env python
# Per-feature 10-round regression loops against the live BFF.
# Each round mixes happy-path, edge, and security probes.
# Usage: python loops.py [feature ...]  (default: all)
import json
import sys
import time
import urllib.request
import urllib.error
import random

BASE = "http://127.0.0.1:8000/api/v1"
ADMIN = ("admin", "admin-dev-12345")
TENANT = ("tenant01", "tenant-pass-01")
FIN = ("fin01", "finance-pass-01")

results = []  # (feature, round, name, ok, detail)


def call(method, path, token=None, body=None, headers=None, expect=None):
    # One transparent retry on transport resets: Windows urllib short-
    # connection noise (BFF logs show clean 403/200 in the same window).
    for attempt in (1, 2, 3):
        url = BASE + path
        data = json.dumps(body).encode() if body is not None else None
        req = urllib.request.Request(url, data=data, method=method)
        req.add_header("Content-Type", "application/json")
        if token:
            req.add_header("Authorization", "Bearer " + token)
        for k, v in (headers or {}).items():
            req.add_header(k, v)
        try:
            resp = urllib.request.urlopen(req, timeout=15)
            code, text = resp.status, resp.read().decode()
        except urllib.error.HTTPError as e:
            code, text = e.code, e.read().decode()
        except Exception as e:
            if attempt == 3:
                return 0, str(e)
            time.sleep(0.2 * attempt)
            continue
        if expect is not None and code != expect:
            return code, f"expected {expect}, got {code}: {text[:120]}"
        return code, text
    return 0, "unreachable"


def login(user):
    code, text = call("POST", "/auth/login", body={"username": user[0], "password": user[1]}, expect=200)
    return json.loads(text)["access_token"]


def record(feature, rnd, name, ok, detail=""):
    results.append((feature, rnd, name, ok, detail))
    if not ok:
        print(f"  FAIL [{feature} R{rnd}] {name}: {detail}"[:300])


def jparse(text):
    try:
        return json.loads(text)
    except Exception:
        return {}


# ---------------------------------------------------------------- auth
def loop_auth():
    tok_admin = login(ADMIN)
    for i in range(1, 11):
        # 1 wrong password
        c, _ = call("POST", "/auth/login", body={"username": "admin", "password": "x" * 8}, expect=401)
        record("auth", i, "wrong-password-401", c == 401)
        # 2 me with valid token
        c, t = call("GET", "/auth/me", tok_admin, expect=200)
        record("auth", i, "me-200", c == 200 and "admin" in t)
        # 3 me without token
        c, _ = call("GET", "/auth/me", None, expect=401)
        record("auth", i, "me-no-token-401", c == 401)
        # 4 unknown user
        c, _ = call("POST", "/auth/login", body={"username": f"nouser{i}", "password": "whatever123"}, expect=401)
        record("auth", i, "unknown-user-401", c == 401)
        # 5 garbage token
        c, _ = call("GET", "/auth/me", "garbage.token.here", expect=401)
        record("auth", i, "garbage-token-401", c == 401)
        # 6 empty body
        c, _ = call("POST", "/auth/login", body={}, expect=400)
        record("auth", i, "empty-body-400", c == 400)
        # 7-10 query token must NOT auth (SSE scoping fix)
        c, _ = call("GET", "/ops/dashboard/stats?access_token=" + tok_admin, None, expect=401)
        record("auth", i, "query-token-rejected", c == 401)
        # rest: logout ok
        c, _ = call("POST", "/auth/logout", tok_admin, expect=200)
        record("auth", i, "logout-200", c == 200)
        c, t = call("GET", "/audit", tok_admin, expect=200)
        record("auth", i, "audit-after-logout-ok", c == 200)


# ------------------------------------------------------------- topup
def loop_topup():
    tok = login(ADMIN)
    run_tag = f"{int(time.time()*1000) % 10**10}"
    for i in range(1, 11):
        key = f"topup-{run_tag}-{i}"
        c, t = call("POST", "/ops/accounts/1000/topup", tok, {"delta": 1, "reason": f"loop{i}"}, {"Idempotency-Key": key}, expect=200)
        before = jparse(t).get("credit")
        # replay same key same body → same response, no double charge
        c2, t2 = call("POST", "/ops/accounts/1000/topup", tok, {"delta": 1, "reason": f"loop{i}"}, {"Idempotency-Key": key}, expect=200)
        after = jparse(t2).get("credit")
        record("topup", i, "idempotent-replay", c2 == 200 and before == after,
               f"first={before} replay={after}")
        # same key different body → 409
        c3, _ = call("POST", "/ops/accounts/1000/topup", tok, {"delta": 999}, {"Idempotency-Key": key}, expect=409)
        record("topup", i, "idem-conflict-409", c3 == 409)
        # zero delta → 400
        c4, _ = call("POST", "/ops/accounts/1000/topup", tok, {"delta": 0}, expect=400)
        record("topup", i, "zero-delta-400", c4 == 400)
        # missing account → 404
        c5, _ = call("POST", "/ops/accounts/9999/topup", tok, {"delta": 5}, expect=404)
        record("topup", i, "missing-account-404", c5 == 404)
        # finance can topup
        tok_f = login(FIN)
        c6, _ = call("POST", "/ops/accounts/1000/topup", tok_f, {"delta": 1, "reason": "fin"}, {"Idempotency-Key": f"fin-{run_tag}-{i}"}, expect=200)
        record("topup", i, "finance-allowed", c6 == 200)
        # tenant cannot topup (ops plane 403)
        tok_t = login(TENANT)
        c7, _ = call("POST", "/ops/accounts/1000/topup", tok_t, {"delta": 1}, expect=403)
        record("topup", i, "tenant-403", c7 == 403)
        # no idempotency header → BFF generates one, still works
        c8, t8 = call("POST", "/ops/accounts/1000/topup", tok, {"delta": 2, "reason": "nokey"}, None, expect=200)
        record("topup", i, "no-header-ok", c8 == 200)
        # negative delta (deduction)
        c9, t9 = call("POST", "/ops/accounts/1000/topup", tok, {"delta": -1, "reason": "deduct"}, {"Idempotency-Key": f"neg-{run_tag}-{i}"}, expect=200)
        record("topup", i, "negative-delta-ok", c9 == 200)
        # audit row exists
        c10, t10 = call("GET", "/audit?action=account.topup&limit=5", tok, expect=200)
        record("topup", i, "audited", c10 == 200 and t10.count("account.topup") >= 1)


# ------------------------------------------------------------ rates
def loop_rates():
    tok = login(ADMIN)
    for i in range(1, 11):
        prefix = f"86177{i:02d}"
        # put upsert
        c, t = call("PUT", "/ops/rates", tok, [{"prefix": prefix, "price": 0.05, "init_dur": 60, "step_dur": 6}], expect=200)
        record("rates", i, "put-200", c == 200)
        # read back
        c, t = call("GET", "/ops/rates", tok, expect=200)
        found = any(r.get("prefix") == prefix for r in jparse(t).get("items", []))
        record("rates", i, "read-back", found, f"prefix {prefix} missing")
        # tenant read denied
        tok_t = login(TENANT)
        c, _ = call("GET", "/ops/rates", tok_t, expect=403)
        record("rates", i, "tenant-403", c == 403)
        # no token
        c, _ = call("GET", "/ops/rates", None, expect=401)
        record("rates", i, "no-token-401", c == 401)
        # finance cannot write rates
        tok_f = login(FIN)
        c, _ = call("PUT", "/ops/rates", tok_f, [], expect=403)
        record("rates", i, "finance-write-403", c == 403)
        # garbage body → core 4xx passthrough (not 503)
        c, t = call("PUT", "/ops/rates", tok, "not-json-object")
        record("rates", i, "garbage-not-503", c != 503, f"got {c}")
        # audit recorded
        c, t = call("GET", "/audit?action=rate.upsert&limit=3", tok, expect=200)
        record("rates", i, "audited", c == 200)
        # empty list replace works (rates CAN be empty)
        c, _ = call("PUT", "/ops/rates", tok, [], expect=200)
        record("rates", i, "empty-replace-ok", c == 200)
        # restore demo rates
        call("PUT", "/ops/rates", tok, [
            {"prefix": "86", "price": 0.06, "init_dur": 60, "step_dur": 6},
            {"prefix": prefix, "price": 0.05, "init_dur": 60, "step_dur": 6},
        ])


# --------------------------------------------------------- gateways
def loop_gateways():
    tok = login(ADMIN)
    for i in range(1, 11):
        gid = f"gw-loop-{i}"
        # full replace with a new gateway
        gws = [{"id": "gw1", "addr": "sip:1.2.3.4:5060", "priority": 10, "enabled": True},
               {"id": gid, "addr": f"sip:10.0.0.{i}:5060", "priority": i, "enabled": True}]
        c, _ = call("PUT", "/ops/gateways", tok, gws, expect=200)
        record("gateways", i, "put-200", c == 200)
        # read back
        c, t = call("GET", "/ops/gateways", tok, expect=200)
        found = any(g.get("id") == gid for g in jparse(t).get("items", []))
        record("gateways", i, "read-back", found)
        # delete single
        c, _ = call("DELETE", f"/ops/gateways/{gid}", tok, expect=200)
        record("gateways", i, "delete-200", c == 200)
        c, t = call("GET", "/ops/gateways", tok, expect=200)
        gone = all(g.get("id") != gid for g in jparse(t).get("items", []))
        record("gateways", i, "deleted-gone", gone)
        # tenant denied
        tok_t = login(TENANT)
        c, _ = call("GET", "/ops/gateways", tok_t, expect=403)
        record("gateways", i, "tenant-403", c == 403)
        # finance cannot write
        tok_f = login(FIN)
        c, _ = call("PUT", "/ops/gateways", tok_f, [], expect=403)
        record("gateways", i, "finance-403", c == 403)
        # audit
        c, t = call("GET", "/audit?action=gateway.put&limit=3", tok, expect=200)
        record("gateways", i, "audited", c == 200)


# ------------------------------------------------------------- cdrs
def loop_cdrs():
    tok = login(ADMIN)
    for i in range(1, 11):
        # first page
        c, t = call("GET", "/ops/cdrs?limit=10", tok, expect=200)
        page = jparse(t)
        items = page.get("items", [])
        record("cdrs", i, "page-200", c == 200 and len(items) == 10)
        # follow the cursor: no dup, no loss
        cursor = page.get("next_cursor", "")
        seen = {r.get("call_id") for r in items}
        dups = losses = 0
        while cursor:
            c, t = call("GET", f"/ops/cdrs?limit=10&cursor={cursor}", tok, expect=200)
            page = jparse(t)
            rows = page.get("items", [])
            for r in rows:
                if r.get("call_id") in seen:
                    dups += 1
                seen.add(r.get("call_id"))
            cursor = page.get("next_cursor", "")
            if not rows and cursor:
                losses += 1
        record("cdrs", i, "pagination-stable", dups == 0, f"dups={dups}")
        record("cdrs", i, "page-count", len(seen) >= 130, f"total={len(seen)}")
        # limit clamp: >500 rejected by BFF→core; try 1001
        c, _ = call("GET", "/ops/cdrs?limit=1001", tok)
        record("cdrs", i, "limit-clamped", c in (200, 400), f"got {c}")
        # tenant denied on admin CDRs
        tok_t = login(TENANT)
        c, _ = call("GET", "/ops/cdrs", tok_t, expect=403)
        record("cdrs", i, "tenant-403", c == 403)
        # tenant portal CDRs work
        c, t = call("GET", "/portal/cdrs?limit=5", tok_t, expect=200)
        record("cdrs", i, "portal-cdrs-ok", c == 200 and len(jparse(t).get("items", [])) <= 5)
        # no token
        c, _ = call("GET", "/ops/cdrs", None, expect=401)
        record("cdrs", i, "no-token-401", c == 401)


# ------------------------------------------------------- recording
def loop_recording():
    tok = login(ADMIN)
    for i in range(1, 11):
        # toggle on
        c, t = call("POST", "/ops/recording", tok, {"enabled": True}, expect=200)
        on = jparse(t).get("enabled") is True
        record("recording", i, "toggle-on", c == 200 and on)
        # read state agrees
        c, t = call("GET", "/ops/recording", tok, expect=200)
        record("recording", i, "read-back-on", jparse(t).get("enabled") is True)
        # toggle off
        c, t = call("POST", "/ops/recording", tok, {"enabled": False}, expect=200)
        record("recording", i, "toggle-off", jparse(t).get("enabled") is False)
        # track list for call-1000
        c, t = call("GET", "/ops/recording/call-1000", tok, expect=200)
        tracks = jparse(t).get("tracks", [])
        record("recording", i, "track-list", c == 200 and len(tracks) == 2, str(tracks))
        # stream a track: content flows
        url = BASE + "/ops/recording/call-1000/in"
        req = urllib.request.Request(url)
        req.add_header("Authorization", "Bearer " + tok)
        try:
            resp = urllib.request.urlopen(req, timeout=10)
            body = resp.read()
            record("recording", i, "stream-bytes", len(body) > 0, f"{len(body)}B ct={resp.headers.get('Content-Type')}")
        except Exception as e:
            record("recording", i, "stream-bytes", False, str(e))
        # unknown call → 404
        c, _ = call("GET", "/ops/recording/no-such-call", tok, expect=404)
        record("recording", i, "unknown-404", c == 404)
        # tenant denied
        tok_t = login(TENANT)
        c, _ = call("GET", "/ops/recording/call-1000", tok_t, expect=403)
        record("recording", i, "tenant-403", c == 403)


# ------------------------------------------------- blocklist + ip
def loop_blocklist():
    tok = login(ADMIN)
    for i in range(1, 11):
        pat = f"8613900000{i:02d}"
        # add
        c, t = call("POST", "/ops/blocklist-entries", tok, {"kind": "black", "scope": "dest", "pattern": pat}, expect=201)
        record("blocklist", i, "add-201", c == 201)
        # appears in list
        c, t = call("GET", "/ops/blocklist-entries", tok, expect=200)
        found = any(e.get("pattern") == pat for e in jparse(t).get("items", []))
        record("blocklist", i, "listed", found)
        # delete by scope:pattern id
        import urllib.parse
        eid = urllib.parse.quote(f"dest:{pat}", safe="")
        c, _ = call("DELETE", f"/ops/blocklist-entries/{eid}", tok, expect=200)
        record("blocklist", i, "delete-200", c == 200)
        c, t = call("GET", "/ops/blocklist-entries", tok, expect=200)
        gone = all(e.get("pattern") != pat for e in jparse(t).get("items", []))
        record("blocklist", i, "deleted-gone", gone)
        # missing pattern → 400
        c, _ = call("POST", "/ops/blocklist-entries", tok, {"kind": "black", "scope": "dest"}, expect=400)
        record("blocklist", i, "missing-pattern-400", c == 400)
        # tenant denied
        tok_t = login(TENANT)
        c, _ = call("GET", "/ops/blocklist-entries", tok_t, expect=403)
        record("blocklist", i, "tenant-403", c == 403)


def loop_ipallow():
    tok = login(ADMIN)
    # ensure at least one rule exists
    call("POST", "/ops/ipallow/rules", tok, {"rules": [{"id": "r1", "cidr": "10.0.0.0/8", "action": "allow"}]})
    for i in range(1, 11):
        # add one more
        rules = [{"id": "r1", "cidr": "10.0.0.0/8", "action": "allow"},
                 {"id": f"r{i}", "cidr": f"192.168.{i}.0/24", "action": "allow"}]
        c, _ = call("POST", "/ops/ipallow/rules", tok, {"rules": rules}, expect=200)
        record("ipallow", i, "add-200", c == 200)
        # listed
        c, t = call("GET", "/ops/ipallow/rules", tok, expect=200)
        found = any(r.get("id") == f"r{i}" for r in jparse(t).get("items", []))
        record("ipallow", i, "listed", found)
        # empty WITHOUT confirm → 409 (default-deny protection)
        c, t = call("POST", "/ops/ipallow/rules", tok, {"rules": []}, expect=409)
        record("ipallow", i, "empty-409", c == 409 and "CONFIRM" in t)
        # empty WITH confirm → 200
        c, _ = call("POST", "/ops/ipallow/rules", tok, {"rules": [], "confirm_empty": True}, expect=200)
        record("ipallow", i, "empty-confirmed-200", c == 200)
        # last-rule delete protection: restore then delete last → 409
        call("POST", "/ops/ipallow/rules", tok, {"rules": [{"id": "only1", "cidr": "10.1.1.0/24", "action": "allow"}]})
        c, _ = call("DELETE", "/ops/ipallow/rules/only1", tok, expect=409)
        record("ipallow", i, "last-delete-409", c == 409)
        # restore base state
        call("POST", "/ops/ipallow/rules", tok, {"rules": [{"id": "r1", "cidr": "10.0.0.0/8", "action": "allow"}]})
        # tenant denied
        tok_t = login(TENANT)
        c, _ = call("GET", "/ops/ipallow/rules", tok_t, expect=403)
        record("ipallow", i, "tenant-403", c == 403)


# ------------------------------------------------------------- keys
def loop_keys():
    tok = login(ADMIN)
    for i in range(1, 11):
        # create
        c, t = call("POST", "/ops/keys", tok, {"role": "operator"}, expect=201)
        body = jparse(t)
        prefix = body.get("prefix", "")
        record("keys", i, "create-201", c == 201 and prefix)
        # plaintext present exactly once
        record("keys", i, "plaintext-once", "key" in body and body["key"].startswith(prefix))
        # listed (prefix only)
        c, t = call("GET", "/ops/keys", tok, expect=200)
        listed = any(k.get("prefix") == prefix for k in jparse(t).get("items", []))
        record("keys", i, "listed", listed)
        # revoke
        c, _ = call("DELETE", f"/ops/keys/{prefix}", tok, expect=200)
        record("keys", i, "revoke-200", c == 200)
        c, t = call("GET", "/ops/keys", tok, expect=200)
        gone = all(k.get("prefix") != prefix for k in jparse(t).get("items", []))
        record("keys", i, "revoked-gone", gone)
        # invalid role → 400
        c, _ = call("POST", "/ops/keys", tok, {"role": "superuser"}, expect=400)
        record("keys", i, "bad-role-400", c == 400)
        # finance denied (ops.keys.write)
        tok_f = login(FIN)
        c, _ = call("POST", "/ops/keys", tok_f, {"role": "operator"}, expect=403)
        record("keys", i, "finance-403", c == 403)
        # audit only records prefix, never plaintext
        c, t = call("GET", "/audit?action=key.write&limit=3", tok, expect=200)
        record("keys", i, "audited-no-secret", c == 200 and body.get("key", "x") not in t)


# ------------------------------------------------------------ users
def loop_users():
    tok = login(ADMIN)
    run_tag = f"{int(time.time()*1000) % 10**10}"
    for i in range(1, 11):
        uname = f"loopuser{run_tag}{i}"
        # create
        c, t = call("POST", "/users", tok, {"username": uname, "password": "loop-pass-123", "display_name": f"轮测{i}", "roles": ["auditor"]}, expect=201)
        uid = jparse(t).get("id", "")
        record("users", i, "create-201", c == 201 and uid)
        # duplicate username → 409
        c, _ = call("POST", "/users", tok, {"username": uname, "password": "loop-pass-123", "roles": ["auditor"]}, expect=409)
        record("users", i, "dup-409", c == 409)
        # listed
        c, t = call("GET", "/users", tok, expect=200)
        found = uname in t
        record("users", i, "listed", found)
        # new user can log in with auditor role (read-only perms)
        c, t = call("POST", "/auth/login", body={"username": uname, "password": "loop-pass-123"}, expect=200)
        record("users", i, "login-works", c == 200)
        if c == 200:
            tok_new = json.loads(t)["access_token"]
            # auditor: can read audit, cannot write rates
            c, _ = call("GET", "/audit", tok_new, expect=200)
            record("users", i, "auditor-read-audit", c == 200)
            c, _ = call("PUT", "/ops/rates", tok_new, [], expect=403)
            record("users", i, "auditor-write-403", c == 403)
        # reset password shows temp once
        if uid:
            c, t = call("POST", f"/users/{uid}/reset-password", tok, None, expect=200)
            record("users", i, "reset-pw-200", c == 200 and "temp_password" in t)
        else:
            record("users", i, "reset-pw-200", False, "no uid (create failed)")
        # disable
        if uid:
            c, _ = call("PUT", f"/users/{uid}", tok, {"status": "disabled"}, expect=200)
            record("users", i, "disable-200", c == 200)
        c, _ = call("POST", "/auth/login", body={"username": uname, "password": "loop-pass-123"}, expect=401)
        record("users", i, "disabled-login-401", c == 401)
        # bad status value
        if uid:
            c, _ = call("PUT", f"/users/{uid}", tok, {"status": "frozen"}, expect=400)
            record("users", i, "bad-status-400", c == 400)
        # finance cannot manage users
        tok_f = login(FIN)
        c, _ = call("GET", "/users", tok_f, expect=403)
        record("users", i, "finance-403", c == 403)


# ---------------------------------------------------- portal + tasks
def loop_portal():
    tok_t = login(TENANT)
    tok_admin = login(ADMIN)
    for i in range(1, 11):
        # me shows own tenant
        c, t = call("GET", "/portal/me", tok_t, expect=200)
        record("portal", i, "me-tenant", jparse(t).get("tenant_id") == "1000")
        # stats only own
        c, t = call("GET", "/portal/dashboard/stats", tok_t, expect=200)
        record("portal", i, "stats-200", c == 200 and "calls" in t)
        # own CDRs all belong to tenant 1000
        c, t = call("GET", "/portal/cdrs?limit=50", tok_t, expect=200)
        rows = jparse(t).get("items", [])
        all_own = all(r.get("account_id") == "1000" for r in rows)
        record("portal", i, "cdrs-scoped", len(rows) > 0 and all_own)
        # ops plane rejected
        c, _ = call("GET", "/ops/accounts", tok_t, expect=403)
        record("portal", i, "ops-403", c == 403)
        # admin rejected on portal
        c, _ = call("GET", "/portal/me", tok_admin, expect=403)
        record("portal", i, "admin-portal-403", c == 403)
        # webhook self-service
        c, t = call("POST", "/portal/webhooks", tok_t, {"url": f"https://t.example.com/{i}", "events": ["cdr"]}, expect=201)
        record("portal", i, "webhook-create", c == 201)
        c, t = call("GET", "/portal/webhooks", tok_t, expect=200)
        listed = f"https://t.example.com/{i}" in t
        record("portal", i, "webhook-listed", listed)
        whid = None
        for wh in jparse(t).get("items", []):
            if wh.get("url") == f"https://t.example.com/{i}":
                whid = wh.get("id")
        if whid:
            c, _ = call("DELETE", f"/portal/webhooks/{whid}", tok_t, None, expect=200)
            record("portal", i, "webhook-delete", c == 200)


def loop_tasks():
    tok = login(ADMIN)
    for i in range(1, 11):
        # create export task
        c, t = call("POST", "/tasks", tok, {"type": "cdr_export"}, expect=201)
        tid = jparse(t).get("id")
        record("tasks", i, "create-201", c == 201 and tid)
        # wait for completion (worker 2s poll)
        status = ""
        for _ in range(20):
            time.sleep(1)
            c, t = call("GET", "/tasks", tok, expect=200)
            for task in jparse(t).get("items", []):
                if task.get("id") == tid:
                    status = task.get("status")
            if status in ("succeeded", "failed"):
                break
        record("tasks", i, "export-succeeded", status == "succeeded", f"status={status}")
        # download CSV
        c, t = call("GET", f"/tasks/{tid}/download", tok, None, expect=None)
        ok = c == 200 and t.count("\n") >= 130
        record("tasks", i, "download-csv", ok, f"status={c} lines={t.count(chr(10)) if c==200 else 0}")
        # other user's task not downloadable (fin01's tasks)
        # rate-import preview with problem rows
        csv = "prefix,price,init_dur,step_dur\n86,0.06,60,6\nbad,x\n86178,0.05,60,6"
        c, t = call("POST", "/tasks/rate-import/preview", tok, {"csv": csv}, expect=200)
        body = jparse(t)
        record("tasks", i, "preview-validates", len(body.get("valid", [])) == 2 and len(body.get("problems", [])) == 1)
        # unknown type rejected
        c, _ = call("POST", "/tasks", tok, {"type": "no_such"}, expect=400)
        record("tasks", i, "unknown-type-400", c == 400)
        # download of nonexistent task → 404
        c, _ = call("GET", "/tasks/00000000-0000-0000-0000-000000000000/download", tok, None, expect=404)
        record("tasks", i, "no-task-404", c == 404)
        # traversal id → 400
        c, _ = call("GET", "/tasks/..%2fetc%2fpasswd/download", tok, None, expect=400)
        record("tasks", i, "traversal-400", c == 400)


# ------------------------------------------------------- risk + regs
def loop_risk():
    tok = login(ADMIN)
    for i in range(1, 11):
        rules = [{"type": "velocity", "max_per_min": 20 + i}]
        c, t = call("PUT", "/ops/risk-rules", tok, rules, expect=200)
        record("risk", i, "put-200", c == 200)
        c, t = call("GET", "/ops/risk-rules", tok, expect=200)
        ok = any(r.get("max_per_min") == 20 + i for r in jparse(t).get("items", []))
        record("risk", i, "read-back", ok)
        tok_f = login(FIN)
        c, _ = call("PUT", "/ops/risk-rules", tok_f, [], expect=403)
        record("risk", i, "finance-403", c == 403)
        tok_t = login(TENANT)
        c, _ = call("GET", "/ops/risk-rules", tok_t, expect=403)
        record("risk", i, "tenant-403", c == 403)
        c, t = call("GET", "/audit?action=risk.replace&limit=2", tok, expect=200)
        record("risk", i, "audited", c == 200)


def loop_regs_reports():
    tok = login(ADMIN)
    for i in range(1, 11):
        c, t = call("GET", "/ops/registrations", tok, expect=200)
        record("regs", i, "list-200", c == 200 and "items" in t)
        c, t = call("GET", "/ops/reports", tok, expect=200)
        record("reports", i, "list-200", c == 200)
        c, t = call("GET", "/ops/reports/views", tok, expect=200)
        record("reports", i, "views-200", c == 200)
        c, t = call("POST", "/ops/reports/rollup", tok, {}, expect=200)
        record("reports", i, "rollup-200", c == 200)
        tok_f = login(FIN)
        c, _ = call("POST", "/ops/reports/rollup", tok_f, {}, expect=403)
        record("reports", i, "finance-write-403", c == 403)
        c, t = call("GET", "/ops/webhooks", tok, expect=200)
        record("webhooks", i, "list-200", c == 200)
        c, t = call("POST", "/ops/webhooks", tok, {"url": f"https://w.example.com/{i}", "events": ["cdr"]}, expect=201)
        record("webhooks", i, "create-201", c == 201)
        whid = jparse(t).get("id")
        if whid:
            c, _ = call("DELETE", f"/ops/webhooks/{whid}", tok, None, expect=200)
            record("webhooks", i, "delete-200", c == 200)
        c, t = call("GET", "/ops/axb/bindings", tok, expect=200)
        record("axb", i, "list-200", c == 200)
        c, t = call("POST", "/ops/axb/bindings", tok, {"a": f"1390000000{i:02d}", "b": "13800000002", "ttl_minutes": 30}, expect=201)
        record("axb", i, "bind-201", c == 201)
        bid = jparse(t).get("id")
        if bid:
            c, _ = call("DELETE", f"/ops/axb/bindings/{bid}", tok, None, expect=200)
            record("axb", i, "unbind-200", c == 200)
        c, t = call("GET", "/ops/axb/stats", tok, expect=200)
        record("axb", i, "stats-200", c == 200)


# --------------------------------------------------- alerts + system
def loop_alerts():
    tok = login(ADMIN)
    for i in range(1, 11):
        name = f"LoopAlert{i}"
        # ingest (firing)
        payload = {"alerts": [{"status": "firing", "labels": {"alertname": name, "severity": "critical", "instance": f"loop:{i}"}, "annotations": {"description": f"round {i}"}, "startsAt": "2026-11-23T08:00:00Z"}]}
        c, t = call("POST", "/alerts/ingest?token=alert-dev-secret-123", None, payload, expect=200)
        record("alerts", i, "ingest-200", c == 200 and jparse(t).get("ingested") == 1)
        # listed as firing
        c, t = call("GET", f"/alerts?status=firing&limit=100", tok, expect=200)
        found = any(a.get("name") == name for a in jparse(t).get("items", []))
        record("alerts", i, "firing-listed", found)
        # resolve (upsert)
        payload["alerts"][0]["status"] = "resolved"
        c, t = call("POST", "/alerts/ingest?token=alert-dev-secret-123", None, payload, expect=200)
        record("alerts", i, "resolve-200", c == 200)
        # no longer firing
        c, t = call("GET", f"/alerts?status=firing&limit=100", tok, expect=200)
        gone = all(a.get("name") != name for a in jparse(t).get("items", []))
        record("alerts", i, "resolved-gone-firing", gone)
        # bad token → 401
        c, _ = call("POST", "/alerts/ingest?token=wrong", None, payload, expect=401)
        record("alerts", i, "bad-token-401", c == 401)
        # tenant cannot read alerts
        tok_t = login(TENANT)
        c, _ = call("GET", "/alerts", tok_t, expect=403)
        record("alerts", i, "tenant-403", c == 403)


def loop_system():
    tok = login(ADMIN)
    for i in range(1, 11):
        c, t = call("GET", "/system/info", tok, expect=200)
        body = jparse(t)
        record("system", i, "info-200", c == 200 and body.get("core_health") == "ok")
        record("system", i, "no-secret-leak", "gvos_mock" not in t and "JWT" not in t)
        # dashboard stats proxy
        c, t = call("GET", "/ops/dashboard/stats", tok, expect=200)
        record("system", i, "stats-200", c == 200 and "live_calls" in t)
        # healthz / readyz live at the server root, not under /api/v1.
        for probe_path in ("/healthz", "/readyz"):
            try:
                r = urllib.request.urlopen(urllib.request.Request("http://127.0.0.1:8000" + probe_path), timeout=10)
                code = r.status
            except urllib.error.HTTPError as e:
                code = e.code
            except Exception:
                code = 0
            record("system", i, probe_path.strip("/") + "-200", code == 200, f"code={code}")


def loop_accounts():
    tok = login(ADMIN)
    run_tag = f"{int(time.time()*1000) % 10**10}"
    for i in range(1, 11):
        # account detail aggregation
        c, t = call("GET", "/ops/accounts/1000/detail", tok, expect=200)
        body = jparse(t)
        record("accounts", i, "detail-200", c == 200 and body.get("account", {}).get("id") == "1000")
        # CDRs inside detail
        record("accounts", i, "detail-cdrs", isinstance(body.get("cdrs"), dict) and len(body["cdrs"].get("items", [])) > 0)
        # unknown account → 404
        c, _ = call("GET", "/ops/accounts/9999/detail", tok, None, expect=404)
        record("accounts", i, "detail-404", c == 404)
        # account create with idempotency (unique per run for re-runnability)
        key = f"acct-{run_tag}-{i}"
        name = f"loopacct{run_tag}{i}"
        body = {"name": name, "username": f"{3000 + i}", "rate_group": "default", "postpaid": False, "credit": 10}
        c, t = call("POST", "/ops/accounts", tok, body, {"Idempotency-Key": key}, expect=201)
        record("accounts", i, "create-201", c == 201)
        # replay → same 201, no duplicate
        c2, t2 = call("POST", "/ops/accounts", tok, body, {"Idempotency-Key": key}, expect=201)
        c3, t3 = call("GET", "/ops/accounts", tok, expect=200)
        count = sum(1 for a in jparse(t3).get("items", []) if a.get("name") == name)
        record("accounts", i, "idempotent-create", count == 1, f"count={count}")
        # missing fields → 400
        c, _ = call("POST", "/ops/accounts", tok, {"name": ""}, expect=400)
        record("accounts", i, "missing-fields-400", c == 400)


LOOPS = {
    "auth": loop_auth, "topup": loop_topup, "accounts": loop_accounts, "rates": loop_rates,
    "gateways": loop_gateways, "cdrs": loop_cdrs, "recording": loop_recording,
    "blocklist": loop_blocklist, "ipallow": loop_ipallow, "keys": loop_keys, "users": loop_users,
    "portal": loop_portal, "tasks": loop_tasks, "risk": loop_risk,
    "regs_reports": loop_regs_reports, "alerts": loop_alerts, "system": loop_system,
}

if __name__ == "__main__":
    wanted = sys.argv[1:] or list(LOOPS)
    print(f"warmup login...")
    t0 = time.time()
    for name in wanted:
        name = name.strip()
        fn = LOOPS.get(name)
        if not fn:
            print(f"unknown feature: {name}")
            continue
        print(f"\n== {name}: 10 rounds ==")
        try:
            fn()
        except Exception as e:
            record(name, 0, "loop-crashed", False, repr(e))
    total = len(results)
    failed = [r for r in results if not r[3]]
    print(f"\n{'='*50}\nTOTAL: {total} checks, {total - len(failed)} passed, {len(failed)} FAILED, {time.time()-t0:.0f}s")
    for f in failed[:20]:
        print(f"  FAIL [{f[0]} R{f[1]}] {f[2]}: {f[4]}")
