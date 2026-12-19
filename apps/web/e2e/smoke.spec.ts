import { test, expect } from '@playwright/test';

const VIEWPORTS = [
  { name: 'mobile-390', width: 390, height: 844 },
  { name: 'desktop-1280', width: 1280, height: 800 },
];

for (const vp of VIEWPORTS) {
  test.describe(`Smoke checks @ ${vp.name}`, () => {
    test.use({ viewport: { width: vp.width, height: vp.height } });

    for (const route of ['/', '/pricing', '/how-it-works', '/login', '/mentors', '/terms', '/privacy']) {
      test(`${route} has no horizontal overflow`, async ({ page }) => {
        await page.goto(route, { waitUntil: 'networkidle' });
        const overflow = await page.evaluate(() => ({
          scrollWidth: document.documentElement.scrollWidth,
          innerWidth: window.innerWidth,
        }));
        expect(overflow.scrollWidth).toBeLessThanOrEqual(overflow.innerWidth);
      });
    }

    test('login fields start empty', async ({ page }) => {
      await page.goto('/login', { waitUntil: 'networkidle' });
      await expect(page.locator('input[name="email"]')).toHaveValue('');
      await expect(page.locator('input[name="password"]')).toHaveValue('');
    });

    test('private route redirects signed-out visitor to /login?next=', async ({ page }) => {
      await page.goto('/mentee/dashboard', { waitUntil: 'networkidle' });
      await expect(page).toHaveURL(/\/login\?next=/);
    });
  });
}
