import { Component, OnDestroy, OnInit, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Meta, Title } from '@angular/platform-browser';
import { RouterLink } from '@angular/router';

@Component({
  selector: 'app-not-found',
  standalone: true,
  imports: [CommonModule, RouterLink],
  template: `
    <section class="wrap" style="padding:88px 20px;text-align:center;max-width:620px;margin:0 auto;color:#cbd5e1">
      <div class="pill pill-gold" style="display:inline-block;margin-bottom:14px">404 · PAGE NOT FOUND</div>
      <h1 style="margin:0 0 12px;font-size:2.25rem;line-height:1.15;color:#ffffff">We couldn't find that page.</h1>
      <p style="margin:0 0 28px;color:#cbd5e1;line-height:1.6">
        The link may be outdated or the route does not exist.
      </p>
      <div style="display:flex;gap:12px;justify-content:center;flex-wrap:wrap">
        <a routerLink="/" class="btn btn-gold btn-sm">Back to Home</a>
        <a routerLink="/mentors" class="btn btn-sm" style="color:#ffffff;border:1px solid rgba(255,255,255,0.35);background:transparent">Browse Mentors</a>
      </div>
    </section>
  `
})
export class NotFoundComponent implements OnInit, OnDestroy {
  private readonly meta = inject(Meta);
  private readonly title = inject(Title);

  ngOnInit(): void {
    this.title.setTitle('Page Not Found (404) | ProMentor');
    this.meta.updateTag({
      name: 'description',
      content: 'The requested page could not be found on ProMentor.'
    });
    this.meta.updateTag({ name: 'robots', content: 'noindex' });
  }

  ngOnDestroy(): void {
    this.meta.updateTag({
      name: 'robots',
      content: 'index, follow, max-image-preview:large, max-snippet:-1, max-video-preview:-1'
    });
  }
}
