import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { MarketplaceRepository } from '../../domain/repositories/marketplace.repository';
import { MentorshipPackage, PackageCredit, SpotlightMentor, WaitlistEntry } from '../../domain/models/marketplace.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiMarketplaceRepository extends MarketplaceRepository {
  private readonly api = inject(ApiClient);

  getSpotlights(): Observable<SpotlightMentor[]> {
    return this.api.get<SpotlightMentor[]>('/marketplace/spotlight');
  }

  getMentorPackages(mentorId: string): Observable<MentorshipPackage[]> {
    return this.api.get<MentorshipPackage[]>(`/marketplace/packages/${mentorId}`);
  }

  createPackage(pkg: Partial<MentorshipPackage>): Observable<MentorshipPackage> {
    return this.api.post<MentorshipPackage>('/marketplace/packages', pkg);
  }

  buyPackage(packageId: string): Observable<{ success: boolean; creditId: string }> {
    return this.api.post<{ success: boolean; creditId: string }>(`/marketplace/packages/${packageId}/buy`, {});
  }

  getUserCredits(): Observable<PackageCredit[]> {
    return this.api.get<PackageCredit[]>('/marketplace/credits');
  }

  getWaitlist(mentorId: string): Observable<WaitlistEntry[]> {
    return this.api.get<WaitlistEntry[]>(`/marketplace/waitlist/${mentorId}`);
  }

  joinWaitlist(mentorId: string): Observable<WaitlistEntry> {
    return this.api.post<WaitlistEntry>(`/marketplace/waitlist/${mentorId}`, {});
  }

  leaveWaitlist(mentorId: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>(`/marketplace/waitlist/${mentorId}`);
  }
}
