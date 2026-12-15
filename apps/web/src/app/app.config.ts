import { ApplicationConfig, inject, provideAppInitializer, provideBrowserGlobalErrorListeners } from '@angular/core';
import { TokenSessionService } from './core/infrastructure/auth/token-session.service';
import { provideRouter, withComponentInputBinding, withViewTransitions, withInMemoryScrolling } from '@angular/router';
import { provideHttpClient, withInterceptors } from '@angular/common/http';

import { routes } from './app.routes';
import { authInterceptor } from './core/infrastructure/api/auth.interceptor';
import { errorInterceptor } from './core/infrastructure/api/error.interceptor';

// Abstract Repositories
import { AuthRepository } from './core/domain/repositories/auth.repository';
import { UserRepository } from './core/domain/repositories/user.repository';
import { MentorRepository } from './core/domain/repositories/mentor.repository';
import { SessionRepository } from './core/domain/repositories/session.repository';
import { PaymentRepository } from './core/domain/repositories/payment.repository';
import { ContentRepository } from './core/domain/repositories/content.repository';
import { CommunicationRepository } from './core/domain/repositories/communication.repository';
import { MarketplaceRepository } from './core/domain/repositories/marketplace.repository';
import { InsightsRepository } from './core/domain/repositories/insights.repository';
import { TrustRepository } from './core/domain/repositories/trust.repository';
import { EnterpriseRepository } from './core/domain/repositories/enterprise.repository';
import { AnalyticsRepository } from './core/domain/repositories/analytics.repository';
import { NotificationRepository } from './core/domain/repositories/notification.repository';
import { ReviewRepository } from './core/domain/repositories/review.repository';
import { GoalTaskRepository } from './core/domain/repositories/goal-task.repository';
import { AsyncReviewRepository } from './core/domain/repositories/async-review.repository';
import { MasterclassRepository } from './core/domain/repositories/masterclass.repository';
import { ProgramRepository } from './core/domain/repositories/program.repository';

// Concrete Implementations
import { ApiAuthRepository } from './core/infrastructure/repositories/api-auth.repository';
import { ApiUserRepository } from './core/infrastructure/repositories/api-user.repository';
import { ApiMentorRepository } from './core/infrastructure/repositories/api-mentor.repository';
import { ApiSessionRepository } from './core/infrastructure/repositories/api-session.repository';
import { ApiPaymentRepository } from './core/infrastructure/repositories/api-payment.repository';
import { ApiContentRepository } from './core/infrastructure/repositories/api-content.repository';
import { ApiCommunicationRepository } from './core/infrastructure/repositories/api-communication.repository';
import { ApiMarketplaceRepository } from './core/infrastructure/repositories/api-marketplace.repository';
import { ApiInsightsRepository } from './core/infrastructure/repositories/api-insights.repository';
import { ApiTrustRepository } from './core/infrastructure/repositories/api-trust.repository';
import { ApiEnterpriseRepository } from './core/infrastructure/repositories/api-enterprise.repository';
import { ApiAnalyticsRepository } from './core/infrastructure/repositories/api-analytics.repository';
import { ApiNotificationRepository } from './core/infrastructure/repositories/api-notification.repository';
import { ApiReviewRepository } from './core/infrastructure/repositories/api-review.repository';
import { ApiGoalTaskRepository } from './core/infrastructure/repositories/api-goal-task.repository';
import { ApiAsyncReviewRepository } from './core/infrastructure/repositories/api-async-review.repository';
import { ApiMasterclassRepository } from './core/infrastructure/repositories/api-masterclass.repository';
import { ApiProgramRepository } from './core/infrastructure/repositories/api-program.repository';

export const appConfig: ApplicationConfig = {
  providers: [
    provideBrowserGlobalErrorListeners(),
    provideAppInitializer(() => inject(TokenSessionService).restoreSession()),
    provideRouter(
      routes,
      withComponentInputBinding(),
      withViewTransitions(),
      withInMemoryScrolling({ scrollPositionRestoration: 'enabled', anchorScrolling: 'enabled' })
    ),
    provideHttpClient(withInterceptors([errorInterceptor, authInterceptor])),
    // Clean Architecture Dependency Injection Providers
    { provide: AuthRepository, useClass: ApiAuthRepository },
    { provide: UserRepository, useClass: ApiUserRepository },
    { provide: MentorRepository, useClass: ApiMentorRepository },
    { provide: SessionRepository, useClass: ApiSessionRepository },
    { provide: PaymentRepository, useClass: ApiPaymentRepository },
    { provide: ContentRepository, useClass: ApiContentRepository },
    { provide: CommunicationRepository, useClass: ApiCommunicationRepository },
    { provide: MarketplaceRepository, useClass: ApiMarketplaceRepository },
    { provide: InsightsRepository, useClass: ApiInsightsRepository },
    { provide: TrustRepository, useClass: ApiTrustRepository },
    { provide: EnterpriseRepository, useClass: ApiEnterpriseRepository },
    { provide: AnalyticsRepository, useClass: ApiAnalyticsRepository },
    { provide: NotificationRepository, useClass: ApiNotificationRepository },
    { provide: ReviewRepository, useClass: ApiReviewRepository },
    { provide: GoalTaskRepository, useClass: ApiGoalTaskRepository },
    { provide: AsyncReviewRepository, useClass: ApiAsyncReviewRepository },
    { provide: MasterclassRepository, useClass: ApiMasterclassRepository },
    { provide: ProgramRepository, useClass: ApiProgramRepository }
  ]
};
