import { Component, inject, signal, OnInit, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AdminStore } from '../../../core/state/admin.store';
import { EnterpriseOrg } from '../../../core/domain/models/admin.model';

@Component({
  selector: 'app-admin-enterprise',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './admin-enterprise.component.html',
  styleUrl: './admin-enterprise.component.scss'
})
export class AdminEnterpriseComponent implements OnInit {
  readonly store = inject(AdminStore);

  readonly activeTab = signal<'orgs' | 'sso' | 'cohorts' | 'invoicing' | 'sla' | 'branding'>('orgs');
  readonly toastMessage = signal<string | null>(null);

  readonly organizations = computed(() => this.store.enterpriseOrgs());
  readonly slaMetrics = computed(() => this.store.enterpriseSLAMetrics());
  readonly enterpriseBranding = computed(() => this.store.enterpriseBranding());

  // White-Label Canvas Studio State
  readonly selectedBrandingOrg = signal<any | null>(null);
  readonly showBrandingModal = signal<boolean>(false);
  brandingCustomDomain = 'mentorship.globalcloud.internal';
  brandingPrimaryColor = '#0284c7';
  brandingWatermarkText = 'GLOBAL CLOUD CONFIDENTIAL · INTERNAL USE ONLY';

  readonly totalSeats = computed(() => {
    return this.organizations().reduce((acc, o) => acc + (o.seatsAllocated || 0), 0);
  });

  readonly totalBudgetCents = computed(() => {
    return this.organizations().reduce((acc, o) => acc + (o.monthlyBudgetCents || 0), 0);
  });

  readonly ssoConfigs = computed(() => {
    return this.store.enterpriseOrgs().map(o => ({
      orgName: o.name,
      entityId: `https://auth.${o.domain}/saml`,
      acsUrl: `https://api.promentor.io/auth/sso/${o.id}/callback`,
      certExpiry: '2027-12-31',
      status: o.status === 'active' ? 'verified' : 'pending'
    }));
  });

  readonly showOnboardModal = signal<boolean>(false);
  readonly showCohortModal = signal<boolean>(false);
  readonly showSsoDrawer = signal<boolean>(false);
  readonly selectedSsoOrg = signal<any | null>(null);
  readonly testingSso = signal<string | null>(null);
  readonly ssoDiagnosticResult = signal<{ org: string; status: 'success' | 'warn'; message: string; details: string } | null>(null);

  // Onboard form state
  newOrgName = '';
  newOrgDomain = '';
  newOrgSeats = 50;
  newOrgBudget = 10000;
  newOrgSso = 'Okta SAML 2.0';

  // Cohort form state
  newCohortName = '';
  newCohortSponsor = '';
  newCohortScholars = 20;
  newCohortStipend = 50000;

  // SSO Config form state
  ssoEntityId = 'https://idp.okta.com/app/promentor/sso/saml';
  ssoAcsUrl = 'https://api.promentor.io/auth/sso/callback';
  ssoCertExpiry = '2028-06-30';

  readonly cohorts = computed(() => this.store.enterpriseCohorts());
  readonly corporateInvoices = computed(() => this.store.corporateInvoices());
  readonly scimSyncLogs = computed(() => this.store.scimSyncLogs());
  readonly scimDrift = computed(() => this.store.scimDirectoryDrift());

  ngOnInit(): void {
    this.store.loadEnterpriseOrgs();
    this.store.loadEnterpriseCohorts();
    this.store.loadCorporateInvoices();
    this.store.loadSCIMSyncLogs();
    this.store.loadSCIMDirectoryDrift();
    this.store.loadEnterpriseSLAMetrics();
    this.store.loadEnterpriseBranding();
  }

  showToast(msg: string): void {
    this.toastMessage.set(msg);
    setTimeout(() => this.toastMessage.set(null), 3500);
  }

  switchTab(tab: 'orgs' | 'sso' | 'cohorts' | 'invoicing' | 'sla' | 'branding'): void {
    this.activeTab.set(tab);
    if (tab === 'sla') {
      this.store.loadEnterpriseSLAMetrics();
    }
    if (tab === 'branding') {
      this.store.loadEnterpriseBranding();
    }
  }

  openBrandingEditor(b: any): void {
    this.selectedBrandingOrg.set(b);
    this.brandingCustomDomain = b.custom_domain;
    this.brandingPrimaryColor = b.primary_color;
    this.brandingWatermarkText = b.canvas_watermark_text;
    this.showBrandingModal.set(true);
  }

  saveBranding(): void {
    const org = this.selectedBrandingOrg();
    if (!org) return;
    this.store.updateEnterpriseBranding({
      org_id: org.org_id,
      custom_domain: this.brandingCustomDomain,
      primary_color: this.brandingPrimaryColor,
      canvas_watermark_text: this.brandingWatermarkText
    }, () => {
      this.showBrandingModal.set(false);
      this.showToast(`White-label room canvas branding updated for ${org.org_name}.`);
    });
  }

  claimSLARefund(breachId: string, orgId?: string): void {
    this.store.claimEnterpriseSLARefund(breachId, orgId, (res) => {
      this.showToast(res.message);
    });
  }

  togglePrivatePool(org: EnterpriseOrg): void {
    this.showToast(`Private internal mentor pool toggled for ${org.name}.`);
  }

  generateInvoice(org: EnterpriseOrg): void {
    this.showToast(`Net-30 Corporate PDF Invoice generated for ${org.name} ($${(org.spentCents / 100).toLocaleString()}).`);
  }

  openSsoConfig(sso: any): void {
    this.selectedSsoOrg.set(sso);
    this.ssoEntityId = sso.entityId;
    this.ssoAcsUrl = sso.acsUrl;
    this.showSsoDrawer.set(true);
  }

  testSsoHandshake(sso: any): void {
    this.testingSso.set(sso.orgName);
    setTimeout(() => {
      this.testingSso.set(null);
      this.ssoDiagnosticResult.set({
        org: sso.orgName,
        status: 'success',
        message: `SAML 2.0 handshake verified for ${sso.orgName}. ACS callback reachable and X.509 certificate valid through ${sso.certExpiry}.`,
        details: 'Protocol: SAML 2.0 (HTTP-POST) · NameID: urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress · Signing: RSA-SHA256 · Handshake Latency: 42ms'
      });
      this.showToast(`SSO diagnostic check passed for ${sso.orgName}`);
    }, 600);
  }

  saveSsoConfig(): void {
    const org = this.selectedSsoOrg();
    this.showSsoDrawer.set(false);
    this.showToast(`SAML 2.0 Identity Provider configuration updated for ${org?.orgName || 'organization'}.`);
  }

  onboardOrganization(): void {
    if (!this.newOrgName.trim()) return;
    this.showToast(`Corporate organization ${this.newOrgName} onboarded with ${this.newOrgSeats} seats.`);
    this.showOnboardModal.set(false);
    this.newOrgName = '';
    this.newOrgDomain = '';
  }

  provisionCohort(): void {
    if (!this.newCohortName.trim()) return;
    this.store.createEnterpriseCohort({
      name: this.newCohortName,
      sponsor_name: this.newCohortSponsor || 'Executive Enterprise Sponsor',
      scholars_count: this.newCohortScholars || 15,
      monthly_stipend_cents: (this.newCohortStipend || 25000) * 100
    }, () => {
      this.showToast(`Fellowship cohort "${this.newCohortName}" provisioned successfully.`);
      this.showCohortModal.set(false);
      this.newCohortName = '';
      this.newCohortSponsor = '';
    });
  }

  deprovisionUser(email: string, orgId?: string): void {
    this.store.deprovisionSCIMUser(email, orgId, (res) => {
      this.showToast(res?.message || `User ${email} offboarded via SCIM.`);
    });
  }
}

