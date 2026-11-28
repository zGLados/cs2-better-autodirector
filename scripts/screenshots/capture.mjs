// Takes the documentation screenshots (docs/images/*.png) of the real frontend
// with a fake backend (mock-wails.js). Run it with scripts/screenshots/run.sh.
import { chromium } from 'playwright';
import { readFileSync } from 'node:fs';

const base = process.env.BASE_URL || 'http://localhost:4173/';
const out = process.env.OUT_DIR || '/out';
const mock = readFileSync(new URL('./mock-wails.js', import.meta.url), 'utf8');

const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1400, height: 900 }, deviceScaleFactor: 1 });
await page.addInitScript(mock);

async function runningDashboard(query, file) {
    await page.goto(base + query);
    await page.click('#startBtn');
    await page.evaluate(() => window.__playMatch());
    await page.waitForTimeout(1500); // let the 500 ms polling fill all widgets
    await page.screenshot({ path: `${out}/${file}` });
}

// 1. Dashboard before starting
await page.goto(base);
await page.waitForTimeout(500);
await page.screenshot({ path: `${out}/dashboard-stopped.png` });

// 2. Dashboard running (default encounter mode)
await runningDashboard('', 'dashboard.png');

// 3. Dashboard running in kill-prediction mode
await runningDashboard('?mode=prediction', 'dashboard-prediction.png');

// 4. Update notice (a newer release exists)
await page.goto(base + '?update=1');
await page.waitForTimeout(800);
await page.screenshot({ path: `${out}/update-banner.png`, clip: { x: 0, y: 0, width: 1400, height: 240 } });

// 5. Settings page with the camera mode on top
await page.goto(base);
await page.click('#settingsBtn');
await page.waitForTimeout(500);
await page.screenshot({ path: `${out}/settings.png` });

// 6. Updates section at the bottom of the settings
await page.locator('#checkUpdates').scrollIntoViewIfNeeded();
const section = page.locator('.settings-section', { hasText: 'Updates' });
await section.screenshot({ path: `${out}/settings-updates.png` });

await browser.close();
console.log('screenshots written to', out);
