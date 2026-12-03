import { Observable } from 'rxjs';
import { MentorshipPackage, PackageCredit, SpotlightMentor, WaitlistEntry } from '../models/marketplace.model';

export abstract class MarketplaceRepository {
  abstract getSpotlights(): Observable<SpotlightMentor[]>;
  abstract getMentorPackages(mentorId: string): Observable<MentorshipPackage[]>;
  abstract createPackage(pkg: Partial<MentorshipPackage>): Observable<MentorshipPackage>;
  abstract buyPackage(packageId: string): Observable<{ success: boolean; creditId: string }>;
  abstract getUserCredits(): Observable<PackageCredit[]>;
  abstract getWaitlist(mentorId: string): Observable<WaitlistEntry[]>;
  abstract joinWaitlist(mentorId: string): Observable<WaitlistEntry>;
  abstract leaveWaitlist(mentorId: string): Observable<{ success: boolean }>;
}
