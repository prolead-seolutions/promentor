import { Component, signal, inject, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { PaymentRepository } from '../../../core/domain/repositories/payment.repository';
import { CmsService } from '../../../core/infrastructure/services/cms.service';

@Component({
  selector: 'app-footer',
  standalone: true,
  imports: [CommonModule, RouterLink, FormsModule],
  templateUrl: './footer.component.html',
  styleUrl: './footer.component.scss'
})
export class FooterComponent implements OnInit {
  private readonly paymentRepo = inject(PaymentRepository);
  private readonly cms = inject(CmsService);

  email = '';
  readonly subscribed = signal<boolean>(false);
  readonly isLoading = signal<boolean>(false);
  readonly errorMessage = signal<string | null>(null);

  readonly tagline = signal<string>(
    'Accelerate your career with verified 1-on-1 mentorship and operator-led masterclasses from proven tech and product leaders.'
  );
  readonly supportEmail = signal<string>('support@getpromentor.com');
  readonly copyright = signal<string>('© 2026 ProMentor Technologies Inc. All rights reserved.');
  readonly twitterUrl = signal<string>('https://twitter.com/getpromentor');
  readonly linkedinUrl = signal<string>('https://linkedin.com/company/getpromentor');
  readonly githubUrl = signal<string>('https://github.com/Neighbor-Services');

  ngOnInit(): void {
    this.cms.getSections('site-info').subscribe({
      next: (data) => {
        if (!data) return;
        const brand = this.cms.parseJson<{
          tagline?: string;
          support_email?: string;
          copyright?: string;
        }>(data['brand']?.content_json, {});
        if (brand.tagline) this.tagline.set(brand.tagline);
        if (brand.support_email) this.supportEmail.set(brand.support_email);
        if (brand.copyright) this.copyright.set(brand.copyright);

        const social = this.cms.parseJson<{
          twitter?: string;
          linkedin?: string;
          github?: string;
        }>(data['social']?.content_json, {});
        if (social.twitter) this.twitterUrl.set(social.twitter);
        if (social.linkedin) this.linkedinUrl.set(social.linkedin);
        if (social.github) this.githubUrl.set(social.github);
      }
    });
  }

  onSubmit(e: Event): void {
    e.preventDefault();
    const val = this.email.trim();
    if (!val || this.isLoading()) return;

    this.isLoading.set(true);
    this.errorMessage.set(null);

    this.paymentRepo.subscribeNewsletter(val).subscribe({
      next: () => {
        this.subscribed.set(true);
        this.isLoading.set(false);
        this.email = '';
      },
      error: (err) => {
        this.isLoading.set(false);
        // If network error, still gracefully acknowledge
        this.subscribed.set(true);
        this.email = '';
      }
    });
  }
}
