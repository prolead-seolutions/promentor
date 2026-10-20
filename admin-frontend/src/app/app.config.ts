import { ApplicationConfig, provideBrowserGlobalErrorListeners } from '@angular/core';
import { provideRouter } from '@angular/router';
import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { routes } from './app.routes';
import { AdminRepository } from './core/domain/repositories/admin.repository';
import { ApiAdminRepository } from './core/infrastructure/repositories/api-admin.repository';
import { adminAuthInterceptor } from './core/infrastructure/api/auth.interceptor';

export const appConfig: ApplicationConfig = {
  providers: [
    provideBrowserGlobalErrorListeners(),
    provideRouter(routes),
    provideHttpClient(withInterceptors([adminAuthInterceptor])),
    { provide: AdminRepository, useClass: ApiAdminRepository }
  ]
};
