import { TestBed } from '@angular/core/testing';
import { Router, ActivatedRouteSnapshot, RouterStateSnapshot, UrlTree } from '@angular/router';
import { adminAuthGuard } from './admin-auth.guard';

describe('adminAuthGuard', () => {
  let mockRouter: {
    createUrlTree: ReturnType<typeof vi.fn>;
  };

  const mockRoute = {} as ActivatedRouteSnapshot;
  const mockState = { url: '/dashboard' } as RouterStateSnapshot;

  beforeEach(() => {
    localStorage.clear();

    mockRouter = {
      createUrlTree: vi.fn().mockImplementation((commands, extras) => ({
        commands,
        extras
      }))
    };

    TestBed.configureTestingModule({
      providers: [
        { provide: Router, useValue: mockRouter }
      ]
    });
  });

  afterEach(() => {
    localStorage.clear();
  });

  it('should redirect to /login with returnUrl if token is not present', () => {
    const result = TestBed.runInInjectionContext(() => adminAuthGuard(mockRoute, mockState));

    expect(mockRouter.createUrlTree).toHaveBeenCalledWith(['/login'], {
      queryParams: { returnUrl: '/dashboard' }
    });
    expect(result).toEqual({
      commands: ['/login'],
      extras: { queryParams: { returnUrl: '/dashboard' } }
    });
  });

  it('should allow access if pm_admin_token is present', () => {
    localStorage.setItem('pm_admin_token', 'valid-admin-jwt-token');

    const result = TestBed.runInInjectionContext(() => adminAuthGuard(mockRoute, mockState));

    expect(result).toBe(true);
    expect(mockRouter.createUrlTree).not.toHaveBeenCalled();
  });
});
