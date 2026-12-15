import { test, expect } from '@playwright/test';

test.describe('Landing page & Mentor Plans / Classes / Certifications / Group Sessions', () => {
  test('anonymous visitor stays on landing page even if API returns 401', async ({ page }) => {
    await page.route('**/api/v1/**', route =>
      route.fulfill({ status: 401, contentType: 'application/json', body: '{"error":"unauthorized"}' })
    );

    await page.goto('/');
    await expect(page).toHaveURL(/\/$/);
    await expect(page.locator('app-landing')).toBeVisible();

    const loginLink = page.locator('a[routerLink="/login"], a[href="/login"]').first();
    if (await loginLink.isVisible()) {
      await loginLink.click();
      await expect(page).toHaveURL(/\/login/);
    }
  });

  test('mentor can create a subscription plan and session package on /mentor/plans', async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('pm_auth_token', 'e2e-mentor-token');
      localStorage.setItem(
        'pm_auth_user',
        JSON.stringify({
          id: 'mentor-e2e-1',
          name: 'Alex Mentor',
          title: 'Staff Engineer',
          role: 'mentor',
          isMentorApproved: true,
          profileComplete: true
        })
      );
    });

    await page.route('**/api/v1/mentors/*/membership-tiers', async route => {
      if (route.request().method() === 'POST') {
        const body = route.request().postDataJSON();
        await route.fulfill({
          status: 201,
          contentType: 'application/json',
          body: JSON.stringify({ id: 'tier-1', mentor_id: 'mentor-e2e-1', is_active: true, ...body })
        });
      } else {
        await route.fulfill({ status: 200, contentType: 'application/json', body: '[]' });
      }
    });

    await page.route('**/api/v1/marketplace/packages**', async route => {
      if (route.request().method() === 'POST') {
        const body = route.request().postDataJSON();
        await route.fulfill({
          status: 201,
          contentType: 'application/json',
          body: JSON.stringify({ id: 'pkg-1', mentor_id: 'mentor-e2e-1', is_active: true, ...body })
        });
      } else {
        await route.fulfill({ status: 200, contentType: 'application/json', body: '[]' });
      }
    });

    await page.route('**/api/v1/**', route =>
      route.fulfill({ status: 200, contentType: 'application/json', body: '[]' })
    );

    await page.goto('/mentor/plans');
    await expect(page.getByRole('heading', { name: /Subscription plans & packages/i })).toBeVisible();

    await page.getByRole('button', { name: /\+ New Subscription Plan/i }).click();
    await page.getByPlaceholder(/Staff Career Accelerator/i).fill('Executive Retainer');
    await page.getByRole('button', { name: /^Create Plan$/i }).click();
    await expect(page.getByText('Executive Retainer')).toBeVisible();

    await page.getByRole('button', { name: /\+ New Session Package/i }).click();
    await page.getByPlaceholder(/5-Session Promotion Prep Pack/i).fill('5-Session Sprint');
    await page.getByRole('button', { name: /^Publish Package$/i }).click();
    await expect(page.getByText('5-Session Sprint')).toBeVisible();
  });

  test('mentee can enroll in a certification programme and join/leave a group session', async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('pm_auth_token', 'e2e-mentee-token');
      localStorage.setItem(
        'pm_auth_user',
        JSON.stringify({
          id: 'mentee-e2e-1',
          name: 'Sam Mentee',
          role: 'mentee'
        })
      );
    });

    await page.route('**/api/v1/cohorts', route =>
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify([
          {
            id: 'cert-1',
            mentor_name: 'Alex Mentor',
            program_type: 'certification',
            title: 'Staff Systems Certification',
            slug: 'staff-systems-cert',
            description: '8-week certification track.',
            role_track: 'Staff Engineer',
            duration_weeks: 8,
            price_cents: 49900,
            billing_interval: 'one_time',
            max_participants: 20,
            start_date: '2027-01-10T09:00:00Z',
            end_date: '2027-03-07T09:00:00Z',
            status: 'published',
            curriculum_json: '[]',
            certificate_title: 'Certified Staff Systems Architect',
            is_certified: true
          }
        ])
      })
    );

    await page.route('**/api/v1/cohorts/cert-1/enroll', route =>
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          id: 'enr-1',
          cohort_id: 'cert-1',
          user_id: 'mentee-e2e-1',
          status: 'enrolled',
          progress_percent: 0,
          completed_modules: 0,
          total_modules: 4,
          enrolled_at: '2026-12-15T14:00:00Z'
        })
      })
    );

    await page.route('**/api/v1/sessions/group', route =>
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify([
          {
            id: 'grp-1',
            mentor_id: 'mentor-e2e-1',
            mentor_name: 'Alex Mentor',
            session_date: '2027-01-15',
            start_time: '17:00:00',
            end_time: '18:00:00',
            status: 'scheduled',
            capacity: 10,
            participant_count: 2,
            topic: 'Distributed Systems Group Q&A'
          }
        ])
      })
    );

    await page.route('**/api/v1/sessions/grp-1/join', route =>
      route.fulfill({ status: 200, contentType: 'application/json', body: '{"message":"ok"}' })
    );

    await page.route('**/api/v1/**', route =>
      route.fulfill({ status: 200, contentType: 'application/json', body: '[]' })
    );

    await page.goto('/mentee/learning');
    await expect(page.getByText('Staff Systems Certification')).toBeVisible();
    await page.getByRole('button', { name: /Subscribe & Enroll/i }).click();
    await expect(page.getByText(/Subscribed & enrolled/i)).toBeVisible();

    await page.goto('/mentee/sessions');
    await expect(page.getByText('Distributed Systems Group Q&A')).toBeVisible();
    await page.getByRole('button', { name: /Join Group Session/i }).click();
    await expect(page.getByRole('button', { name: /Joined ✓ \(Leave\)/i })).toBeVisible();
  });
});
