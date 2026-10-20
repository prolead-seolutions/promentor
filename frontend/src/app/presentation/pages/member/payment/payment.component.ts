import { Component, inject, OnInit, signal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AppStore } from '@presentation/state/app.store';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';
import { PaymentRepository } from '@core/domain/repositories/payment.repository';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { Mentor } from '@core/domain/models/mentor.model';
import { MentorshipSession } from '@core/domain/models/session.model';

@Component({
  selector: 'app-payment',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './payment.component.html',
  styleUrl: './payment.component.scss'
})
export class PaymentComponent implements OnInit {
  private readonly router = inject(Router);
  private readonly store = inject(AppStore);
  private readonly mentorRepo = inject(MentorRepository);
  private readonly paymentRepo = inject(PaymentRepository);
  private readonly sessionRepo = inject(SessionRepository);

  readonly mentor = signal<Mentor | null>(null);

  selectedTab: 'card' | 'paypal' = 'card';
  cardNumber = '';
  expiry = '';
  cvc = '';
  country = 'United States';

  basePrice = 0;
  sessionTotal = 0;
  bookingDate = '';
  bookingTopic = '';
  processing = false;
  errorMessage = signal<string | null>(null);

  // Coupons & Currencies
  couponCode = '';
  couponDiscount = 0;
  couponApplied = false;
  couponMessage = signal<string | null>(null);
  selectedCurrency = 'USD';
  currencies = ['USD', 'EUR', 'GBP', 'CAD'];

  ngOnInit(): void {
    const intent = this.store.bookingIntent();
    const sel = this.store.selectedMentor();

    if (intent) {
      this.bookingDate = `${intent.date} at ${intent.time}`;
      this.bookingTopic = intent.topic;
      this.basePrice = intent.price || 0;
      this.sessionTotal = this.basePrice;
    }

    if (sel) {
      this.mentor.set(sel);
      if (!intent && sel.ratePerHour) {
        this.basePrice = Math.round((sel.ratePerHour / 60) * 45);
        this.sessionTotal = this.basePrice;
      }
    } else if (intent?.mentorId) {
      this.mentorRepo.getMentorById(intent.mentorId).subscribe({
        next: (m) => {
          if (m) {
            this.mentor.set(m);
            if (!this.basePrice && m.ratePerHour) {
              this.basePrice = Math.round((m.ratePerHour / 60) * 45);
              this.sessionTotal = this.basePrice;
            }
          }
        },
        error: () => {}
      });
    }
  }

  onCurrencyChange(newCurr: string): void {
    this.selectedCurrency = newCurr;
    if (newCurr === 'USD') {
      this.sessionTotal = this.basePrice - this.couponDiscount;
      return;
    }
    this.paymentRepo.convertCurrency(this.basePrice - this.couponDiscount, 'USD', newCurr).subscribe({
      next: (res) => {
        this.sessionTotal = Math.round(res.convertedAmount);
      },
      error: () => {}
    });
  }

  applyCoupon(): void {
    const code = this.couponCode.trim().toUpperCase();
    if (!code) return;

    this.paymentRepo.validateCoupon(code).subscribe({
      next: (res: any) => {
        if (res && res.valid) {
          this.couponApplied = true;
          const discountPct = res.discountPercent || res.discount_percent || 20;
          this.couponDiscount = Math.round((this.basePrice * discountPct) / 100);
          this.sessionTotal = Math.max(1, this.basePrice - this.couponDiscount);
          this.couponMessage.set(`Coupon applied: ${discountPct}% discount!`);
        } else {
          this.couponMessage.set('Invalid or expired coupon code.');
        }
      },
      error: () => {
        this.couponMessage.set('Unable to validate promo code.');
      }
    });
  }

  onPay(): void {
    const m = this.mentor();
    if (!m) return;

    this.processing = true;
    this.errorMessage.set(null);

    const intent = this.store.bookingIntent();
    const mentorId = intent?.mentorId || m.id;
    let scheduledAt = new Date().toISOString();
    if (intent?.date) {
      const parsedDate = new Date(`${intent.date}T${intent.time || '14:00'}:00`);
      if (!isNaN(parsedDate.getTime())) {
        scheduledAt = parsedDate.toISOString();
      }
    }

    const topic = intent?.topic || this.bookingTopic || '1:1 Mentorship Strategy Session';

    // 1. Create real session in PostgreSQL database
    this.sessionRepo.bookSession({
      mentorId,
      scheduledAt,
      durationMinutes: intent?.durationMinutes || 45,
      topic
    }).subscribe({
      next: (sess: MentorshipSession) => {
        this.store.confirmedSession.set(sess);
        this.store.activeSession.set(sess);

        // 2. Process Escrow Payment
        const amountCents = Math.round(this.sessionTotal * 100);
        this.paymentRepo.processPayment({
          sessionId: sess.id,
          mentorId,
          amountCents,
          currency: this.selectedCurrency,
          paymentMethod: this.selectedTab
        }).subscribe({
          next: () => {
            this.processing = false;
            this.router.navigate(['/member/confirmed']);
          },
          error: (err) => {
            this.processing = false;
            this.errorMessage.set(err?.message || 'Payment processing failed. Please try again.');
          }
        });
      },
      error: (err) => {
        this.processing = false;
        this.errorMessage.set(err?.message || 'Failed to book session. Please try again.');
      }
    });
  }
}
