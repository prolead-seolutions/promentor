import { Injectable, inject } from '@angular/core';
import { Title, Meta } from '@angular/platform-browser';
import { DOCUMENT } from '@angular/common';

export interface SeoConfig {
  title?: string;
  description?: string;
  keywords?: string;
  ogImage?: string;
  ogUrl?: string;
  canonicalUrl?: string;
}

@Injectable({
  providedIn: 'root'
})
export class SeoService {
  private readonly titleService = inject(Title);
  private readonly metaService = inject(Meta);
  private readonly document = inject(DOCUMENT);

  private readonly defaultTitle = 'ProMentor — Mentorship & Masterclasses From Proven Leaders';
  private readonly defaultDesc = 'Accelerate your career with 1-on-1 verified mentorship, interactive masterclasses, and executive guidance.';
  private readonly defaultImage = 'https://getpromentor.com/images/og-preview.png';
  private readonly baseUrl = 'https://getpromentor.com';

  updateTags(config: SeoConfig = {}): void {
    const fullTitle = config.title
      ? (config.title.includes('ProMentor') ? config.title : `${config.title} | ProMentor`)
      : this.defaultTitle;
    const desc = config.description || this.defaultDesc;
    const img = config.ogImage || this.defaultImage;
    const url = config.canonicalUrl || (this.document.location ? this.document.location.href : this.baseUrl);

    // Document Title
    this.titleService.setTitle(fullTitle);

    // Meta Description & Keywords
    this.metaService.updateTag({ name: 'description', content: desc });
    if (config.keywords) {
      this.metaService.updateTag({ name: 'keywords', content: config.keywords });
    }

    // OpenGraph
    this.metaService.updateTag({ property: 'og:title', content: fullTitle });
    this.metaService.updateTag({ property: 'og:description', content: desc });
    this.metaService.updateTag({ property: 'og:image', content: img });
    this.metaService.updateTag({ property: 'og:url', content: url });

    // Twitter Cards
    this.metaService.updateTag({ name: 'twitter:title', content: fullTitle });
    this.metaService.updateTag({ name: 'twitter:description', content: desc });
    this.metaService.updateTag({ name: 'twitter:image', content: img });

    // Canonical Tag
    this.updateCanonicalLink(url);
  }

  private updateCanonicalLink(url: string): void {
    let link: HTMLLinkElement | null = this.document.querySelector("link[rel='canonical']");
    if (!link) {
      link = this.document.createElement('link');
      link.setAttribute('rel', 'canonical');
      this.document.head.appendChild(link);
    }
    link.setAttribute('href', url);
  }
}
