import { ComponentFixture, TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { describe, it, expect, beforeEach, vi } from 'vitest';
import { PaymentComponent } from './payment.component';
import { AppStore } from '@presentation/state/app.store';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';
import { PaymentRepository } from '@core/domain/repositories/payment.repository';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { Router, provideRouter } from '@angular/router';

describe('PaymentComponent', () => {
  let component: PaymentComponent;
  let fixture: ComponentFixture<PaymentComponent>;
  let mockStore: any;
  let mockMentorRepo: any;
  let mockPaymentRepo: any;
  let mockSessionRepo: any;
  let mockRouter: any;

  const mockIntent = {
    mentorId: 'm-456',
    mentorName: 'Linus Torvalds',
    topic: 'Kernel Microarchitecture',
    outcome: 'Lockless Data Structures',
    durationMinutes: 45,
    date: '2026-12-01',
    time: '3:00 PM',
    price: 150
  };

  const mockMethods = [
    {
      id: 'pm_card_visa',
      brand: 'visa',
      last4: '4242',
      expMonth: 12,
      expYear: 2028,
      isDefault: true
    }
  ];

  beforeEach(async () => {
    mockStore = {
      bookingIntent: vi.fn().mockReturnValue(mockIntent),
      selectedMentor: vi.fn().mockReturnValue(null)
    };

    mockMentorRepo = {
      getMentorById: vi.fn().mockReturnValue(of({
        id: 'm-456',
        name: 'Linus Torvalds',
        ratePerHour: 200
      }))
    };

    mockPaymentRepo = {
      getPaymentMethods: vi.fn().mockReturnValue(of(mockMethods)),
      convertCurrency: vi.fn().mockReturnValue(of({ convertedAmount: 138, targetCurrency: 'EUR' })),
      validateCoupon: vi.fn().mockReturnValue(of({ valid: true, discountPercent: 20 }))
    };

    mockSessionRepo = {
      createSession: vi.fn().mockReturnValue(of({ id: 'sess-999' }))
    };

    mockRouter = {
      navigate: vi.fn()
    };

    await TestBed.configureTestingModule({
      imports: [PaymentComponent],
      providers: [
        provideRouter([]),
        { provide: AppStore, useValue: mockStore },
        { provide: MentorRepository, useValue: mockMentorRepo },
        { provide: PaymentRepository, useValue: mockPaymentRepo },
        { provide: SessionRepository, useValue: mockSessionRepo }
      ]
    }).compileComponents();

    fixture = TestBed.createComponent(PaymentComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should initialize prices and intent details from store', () => {
    expect(component.bookingDate).toBe('2026-12-01 at 3:00 PM');
    expect(component.bookingTopic).toBe('Kernel Microarchitecture');
    expect(component.basePrice).toBe(150);
    expect(component.sessionTotal).toBe(150);
  });

  it('should load saved payment methods and select first default', () => {
    expect(mockPaymentRepo.getPaymentMethods).toHaveBeenCalled();
    expect(component.savedPaymentMethods().length).toBe(1);
    expect(component.selectedPaymentMethodId()).toBe('pm_card_visa');
  });

  it('should apply valid coupon discount and update sessionTotal', () => {
    component.couponCode = 'PROMENTOR20';
    component.applyCoupon();

    expect(mockPaymentRepo.validateCoupon).toHaveBeenCalledWith('PROMENTOR20');
    expect(component.couponApplied).toBe(true);
    // 20% of 150 = 30
    expect(component.couponDiscount).toBe(30);
    expect(component.sessionTotal).toBe(120);
  });

  it('should convert currency and update sessionTotal', () => {
    component.onCurrencyChange('EUR');

    expect(component.selectedCurrency).toBe('EUR');
    expect(mockPaymentRepo.convertCurrency).toHaveBeenCalledWith(150, 'USD', 'EUR');
    expect(component.sessionTotal).toBe(138);
  });
});
