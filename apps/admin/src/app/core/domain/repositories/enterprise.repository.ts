import { Observable } from 'rxjs';
import { EnterpriseOrg } from '../models';

export abstract class EnterpriseRepository {
  abstract getOrganizations(): Observable<EnterpriseOrg[]>;
}
