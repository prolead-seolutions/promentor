import { Observable } from 'rxjs';
import { FraudAlert, ContentModerationItem } from '../models';

export abstract class ModerationRepository {
  abstract getContentModerationQueue(): Observable<ContentModerationItem[]>;
  abstract moderateContent(contentId: string, action: 'approve' | 'remove'): Observable<{ success: boolean }>;
  abstract getFraudAlerts(): Observable<FraudAlert[]>;
  abstract dismissFraudAlert(alertId: string): Observable<{ success: boolean }>;
}
