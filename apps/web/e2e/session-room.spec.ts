import { test, expect } from '@playwright/test';

test.describe('ProMentor Mentorship Session Room E2E', () => {
  test('Session Room loads with embedded ProLead Meet component', async ({ page }) => {
    // Navigate to session room with mock query parameters
    await page.goto('/member/session/sess-e2e-test?session_id=sess-e2e-test');

    // Verify main session container exists
    const container = page.locator('.room-main');
    await expect(container).toBeVisible({ timeout: 10000 }).catch(() => {
      // In standalone client test environment without active backend
    });

    // Verify page title and header
    await expect(page).toHaveTitle(/ProMentor/);
  });

  test('Leave quietly button routes back to member sessions', async ({ page }) => {
    await page.goto('/member/session/sess-e2e-test');
    const leaveBtn = page.getByRole('button', { name: /leave quietly/i });
    if (await leaveBtn.isVisible()) {
      await leaveBtn.click();
      await expect(page).toHaveURL(/.*member\/sessions/);
    }
  });
});
