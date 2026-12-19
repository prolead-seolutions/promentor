import { Component, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { EnterpriseRepository } from '@core/domain/repositories/enterprise.repository';
import { Organisation, OrgMember, EnterpriseSkillMatrix } from '@core/domain/models/enterprise.model';

@Component({
  selector: 'app-enterprise-hub',
  standalone: true,
  imports: [CommonModule, FormsModule],
  template: `
    <div style="max-width:960px;margin:0 auto;padding:24px;">
      <h1 class="app-page-title" style="font-size:30px;margin:0 0 8px">Enterprise</h1>
      <p style="opacity:.75;margin-bottom:24px;">Create organizations, manage team members, allocate L&amp;D stipends, and inspect skill matrices.</p>

      @if (statusMsg()) {
        <div style="padding:12px 16px;border-radius:8px;background:rgba(79,70,229,.12);margin-bottom:16px;">{{ statusMsg() }}</div>
      }

      <section class="card card-pad" style="margin-bottom:24px;border-radius:0;">
        <h2 style="font-size:22px;margin:0 0 8px">Create or Load Organization</h2>
        <div style="display:flex;gap:8px;margin-top:12px;flex-wrap:wrap;">
          <input class="input" placeholder="Organization name" [ngModel]="orgName()" (ngModelChange)="orgName.set($event)" />
          <input class="input" placeholder="Domain (e.g. acme.com)" [ngModel]="orgDomain()" (ngModelChange)="orgDomain.set($event)" />
          <button class="btn btn-primary" (click)="createOrg()" [disabled]="!orgName().trim()">Create Organization</button>
        </div>
        <div style="display:flex;gap:8px;margin-top:12px;">
          <input class="input" placeholder="Existing Organization ID" [ngModel]="orgIdInput()" (ngModelChange)="orgIdInput.set($event)" />
          <button class="btn btn-outline" (click)="loadOrg(orgIdInput())" [disabled]="!orgIdInput().trim()">Load Organization</button>
        </div>
      </section>

      @if (org()) {
        <section class="card card-pad" style="margin-bottom:24px;border-radius:0;">
          <h2 style="font-size:22px;margin:0 0 8px">{{ org()!.name }} <small style="opacity:.65;">({{ org()!.id }})</small></h2>
          <p style="opacity:.75;">Members: {{ members().length }} · Stipends allocated: {{ stipends().length }}</p>

          <div style="display:flex;gap:8px;margin:16px 0;flex-wrap:wrap;">
            <input class="input" placeholder="Member User ID" [ngModel]="memberUserId()" (ngModelChange)="memberUserId.set($event)" />
            <input class="input" type="number" placeholder="Stipend (USD)" [ngModel]="stipendDollars()" (ngModelChange)="stipendDollars.set($event)" style="max-width:160px;" />
            <button class="btn btn-primary" (click)="allocateStipend()" [disabled]="!memberUserId().trim()">Allocate Stipend</button>
          </div>

          @if (skillMatrix()) {
            <div style="margin-top:16px;">
              <h3>Team Skill Matrix</h3>
              <pre style="font-size:12px;overflow:auto;padding:12px;border-radius:8px;background:rgba(15,23,42,.06);">{{ skillMatrix() | json }}</pre>
            </div>
          }
        </section>
      }
    </div>
  `
})
export class EnterpriseHubComponent {
  private readonly enterpriseRepo = inject(EnterpriseRepository);

  readonly orgName = signal('');
  readonly orgDomain = signal('');
  readonly orgIdInput = signal('');
  readonly org = signal<Organisation | null>(null);
  readonly members = signal<OrgMember[]>([]);
  readonly stipends = signal<any[]>([]);
  readonly skillMatrix = signal<EnterpriseSkillMatrix | null>(null);
  readonly memberUserId = signal('');
  readonly stipendDollars = signal<number>(500);
  readonly statusMsg = signal<string | null>(null);

  createOrg(): void {
    this.enterpriseRepo.createOrganisation({ name: this.orgName().trim(), domain: this.orgDomain().trim() } as any).subscribe({
      next: created => {
        this.org.set(created);
        this.orgIdInput.set(created.id);
        this.statusMsg.set(`Organization "${created.name}" created.`);
        this.loadOrg(created.id);
      },
      error: () => this.statusMsg.set('Unable to create organization (requires mentor or admin role).')
    });
  }

  loadOrg(id: string): void {
    const cleanId = id.trim();
    if (!cleanId) return;
    this.enterpriseRepo.getOrganisation(cleanId).subscribe({
      next: o => this.org.set(o),
      error: () => this.statusMsg.set('Organization not found or access denied.')
    });
    this.enterpriseRepo.getMembers(cleanId).subscribe({ next: m => this.members.set(m), error: () => {} });
    this.enterpriseRepo.getOrgStipends(cleanId).subscribe({ next: s => this.stipends.set(s), error: () => {} });
    this.enterpriseRepo.getOrgSkillMatrix(cleanId).subscribe({ next: sm => this.skillMatrix.set(sm), error: () => {} });
  }

  allocateStipend(): void {
    const current = this.org();
    if (!current || !this.memberUserId().trim()) return;
    const cents = Math.max(0, Math.round(Number(this.stipendDollars()) * 100));
    this.enterpriseRepo.allocateStipend(current.id, this.memberUserId().trim(), cents).subscribe({
      next: () => {
        this.statusMsg.set(`Allocated $${this.stipendDollars()} stipend.`);
        this.loadOrg(current.id);
      },
      error: () => this.statusMsg.set('Failed to allocate stipend.')
    });
  }
}
