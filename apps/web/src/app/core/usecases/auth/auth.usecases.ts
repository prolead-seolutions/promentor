import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { AuthRepository } from '../../domain/repositories/auth.repository';
import { User, UserRole } from '../../domain/models/user.model';
import {
  LoginCredentials,
  AuthSession,
  RegisterPayload,
  ForgotPasswordRequest,
  ResetPasswordRequest,
  ChangePasswordRequest
} from '../../domain/models/auth.model';

@Injectable({ providedIn: 'root' })
export class LoginUseCase {
  private readonly authRepo = inject(AuthRepository);

  execute(credentials: LoginCredentials): Observable<AuthSession> {
    return this.authRepo.login(credentials);
  }
}

@Injectable({ providedIn: 'root' })
export class RegisterUseCase {
  private readonly authRepo = inject(AuthRepository);

  execute(payload: RegisterPayload): Observable<AuthSession> {
    return this.authRepo.register(payload);
  }
}

@Injectable({ providedIn: 'root' })
export class GetCurrentUserUseCase {
  private readonly authRepo = inject(AuthRepository);

  execute(): Observable<User | null> {
    return this.authRepo.getCurrentUser();
  }
}

@Injectable({ providedIn: 'root' })
export class SwitchRoleUseCase {
  private readonly authRepo = inject(AuthRepository);

  execute(role: UserRole): Observable<User> {
    return this.authRepo.switchRole(role);
  }
}

@Injectable({ providedIn: 'root' })
export class ForgotPasswordUseCase {
  private readonly authRepo = inject(AuthRepository);

  execute(request: ForgotPasswordRequest): Observable<{ message: string }> {
    return this.authRepo.forgotPassword(request);
  }
}

@Injectable({ providedIn: 'root' })
export class ResetPasswordUseCase {
  private readonly authRepo = inject(AuthRepository);

  execute(request: ResetPasswordRequest): Observable<{ message: string }> {
    return this.authRepo.resetPassword(request);
  }
}

@Injectable({ providedIn: 'root' })
export class LogoutUseCase {
  private readonly authRepo = inject(AuthRepository);

  execute(): Observable<void> {
    return this.authRepo.logout();
  }
}
