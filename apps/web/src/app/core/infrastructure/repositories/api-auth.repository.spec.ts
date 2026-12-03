import { TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { ApiAuthRepository } from './api-auth.repository';
import { ApiClient } from '../api/api-client.service';

describe('ApiAuthRepository', () => {
  let repo: ApiAuthRepository;
  let mockApiClient: {
    get: ReturnType<typeof vi.fn>;
    post: ReturnType<typeof vi.fn>;
  };

  beforeEach(() => {
    localStorage.clear();

    mockApiClient = {
      get: vi.fn(),
      post: vi.fn()
    };

    TestBed.configureTestingModule({
      providers: [
        ApiAuthRepository,
        { provide: ApiClient, useValue: mockApiClient }
      ]
    });

    repo = TestBed.inject(ApiAuthRepository);
  });

  afterEach(() => {
    localStorage.clear();
  });

  it('should authenticate user and store token in localStorage', () => {
    const mockResponse = {
      token: 'jwt-test-token-123',
      user: {
        id: 'usr-1',
        email: 'alice@example.com',
        role: 'mentee'
      },
      profile: {
        first_name: 'Alice',
        last_name: 'Smith'
      }
    };

    mockApiClient.post.mockReturnValue(of(mockResponse));

    let sessionResult: any;
    repo.login({ email: 'alice@example.com', password: 'SecretPassword1!' }).subscribe((session) => {
      sessionResult = session;
    });

    expect(mockApiClient.post).toHaveBeenCalledWith('/auth/login', {
      email: 'alice@example.com',
      password: 'SecretPassword1!'
    });
    expect(sessionResult).toBeDefined();
    expect(sessionResult.token).toBe('jwt-test-token-123');
    expect(sessionResult.user.email).toBe('alice@example.com');
    expect(sessionResult.user.name).toBe('Alice Smith');
    expect(localStorage.getItem('pm_auth_token')).toBe('jwt-test-token-123');
  });

  it('should clear stored session on logout', () => {
    localStorage.setItem('pm_auth_token', 'jwt-test-token-123');
    localStorage.setItem('pm_auth_user', JSON.stringify({ id: 'usr-1', email: 'alice@example.com' }));
    mockApiClient.post.mockReturnValue(of(void 0));

    repo.logout().subscribe();

    expect(localStorage.getItem('pm_auth_token')).toBeNull();
    expect(localStorage.getItem('pm_auth_user')).toBeNull();
  });
});
