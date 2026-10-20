import { Observable } from 'rxjs';
import { User, UserRole } from '../models/user.model';
import {
  LoginCredentials,
  RegisterPayload,
  AuthSession,
  AuthResponse,
  MFASetupResponse,
  PasskeyChallengeResponse,
  ForgotPasswordRequest,
  ResetPasswordRequest,
  ChangePasswordRequest
} from '../models/auth.model';

export abstract class AuthRepository {
  abstract login(credentials: LoginCredentials): Observable<AuthSession>;
  abstract register(payload: RegisterPayload): Observable<AuthSession>;
  abstract getCurrentUser(): Observable<User | null>;
  abstract logout(): Observable<void>;
  abstract refreshToken(refreshToken: string): Observable<AuthResponse>;
  abstract switchRole(role: UserRole): Observable<User>;

  // MFA & Security
  abstract setupMFA(): Observable<MFASetupResponse>;
  abstract verifyMFA(code: string): Observable<{ success: boolean }>;

  // Passkeys
  abstract getPasskeyLoginChallenge(): Observable<PasskeyChallengeResponse>;
  abstract verifyPasskeyLogin(credential: any): Observable<AuthSession>;
  abstract getPasskeyRegisterChallenge(): Observable<PasskeyChallengeResponse>;
  abstract verifyPasskeyRegister(credential: any): Observable<{ success: boolean }>;

  abstract loginWithOAuth(provider: string, payload: { email: string; oauth_id?: string; first_name?: string; last_name?: string; role?: string }): Observable<AuthSession>;
  abstract resendVerificationEmail(email: string): Observable<{ message: string }>;

  // Password Recovery & Change
  abstract forgotPassword(req: ForgotPasswordRequest): Observable<{ message: string; reset_token?: string }>;
  abstract resetPassword(req: ResetPasswordRequest): Observable<{ message: string }>;
  abstract changePassword(req: ChangePasswordRequest): Observable<{ message: string }>;
  abstract verifyEmail(token: string): Observable<{ message: string }>;
  abstract sendVerificationEmail(): Observable<{ message: string }>;
  abstract deleteAccount(): Observable<void>;
}
