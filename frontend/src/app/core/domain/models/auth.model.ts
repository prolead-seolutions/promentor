import { User, UserRole } from './user.model';

export interface LoginCredentials {
  email: string;
  password?: string;
  role?: UserRole;
}

export interface RegisterPayload {
  name: string;
  email: string;
  password?: string;
  role: UserRole;
  title?: string;
  company?: string;
  goals?: string[];
}

export interface AuthSession {
  token: string;
  refreshToken?: string;
  user: User;
}

export interface AuthResponse {
  token: string;
  refreshToken?: string;
  refresh_token?: string;
  user: User;
  mfaRequired?: boolean;
}

export interface MFASetupResponse {
  secret: string;
  qrCodeUrl: string;
  recoveryCodes: string[];
}

export interface PasskeyChallengeResponse {
  challenge: string;
  rpId: string;
  user: {
    id: string;
    name: string;
    displayName: string;
  };
}

export interface ForgotPasswordRequest {
  email: string;
}

export interface ResetPasswordRequest {
  token: string;
  newPassword: string;
}

export interface ChangePasswordRequest {
  currentPassword: string;
  newPassword: string;
}
