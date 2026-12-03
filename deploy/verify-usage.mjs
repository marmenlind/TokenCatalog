// Independent read of the production database; no Cloudflare access required.
import { DatabaseSync } from 'node:sqlite';

const db = new DatabaseSync(process.argv[2] || '/usage/usage.sqlite', { readOnly: true });
const until = new Date();
until.setUTCHours(0, 0, 0, 0);
const from = new Date(until);
from.setUTCDate(from.getUTCDate() - 30);
const iso = date => date.toISOString().replace('.000Z', 'Z');
const tools = db.prepare(`SELECT tool, SUM(count) AS calls FROM totals
 WHERE hour>=? AND hour<? AND event='mcp_call' AND method='tools/call' AND success=1
 GROUP BY tool ORDER BY calls DESC, tool`).all(iso(from), iso(until));
const tokens = db.prepare(`SELECT COALESCE(SUM(tokens),0) AS tokens FROM deliveries
 WHERE hour>=? AND hour<? AND source='mcp'`).get(iso(from), iso(until));
console.log(JSON.stringify({
  from: iso(from), until: iso(until),
  trackingStarted: db.prepare("SELECT value FROM metadata WHERE key='started'").get()?.value || '',
  totalCalls: tools.reduce((total, row) => total + row.calls, 0), tools,
  mcpTokensDelivered: tokens.tokens,
}, null, 2));
db.close();
