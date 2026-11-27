import { ComponentFixture, TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { describe, it, expect, beforeEach, vi } from 'vitest';
import { BookingComponent } from './booking.component';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';
import { AppStore } from '@presentation/state/app.store';
import { Router } from '@angular/router';

describe('BookingComponent', () => {
  let component: BookingComponent;
  let fixture: ComponentFixture<BookingComponent>;
  let mockMentorRepo: any;
  let mockStore: any;
  let mockRouter: any;

  const mockMentor = {
    id: 'm-123',
    name: 'Dr. Sarah Connor',
    title: 'Principal Systems Architect',
    company: 'SkyNet Resilience',
    avatarUrl: '/avatars/sarah.jpg',
    bio: 'Distributed systems and resilience engineering mentor.',
    ratePerHour: 180,
    rating: 4.95,
    reviewsCount: 42,
    badge: 'Verified Staff',
    verified: true,
    industry: 'Cloud Infrastructure',
    experienceYears: 15,
    topics: ['Distributed Systems', 'Chaos Engineering']
  };

  beforeEach(async () => {
    mockMentorRepo = {
      getFeaturedMentors: vi.fn().mockReturnValue(of([mockMentor])),
      getMentorById: vi.fn().mockReturnValue(of(mockMentor))
    };

    mockStore = {
      selectedMentor: vi.fn().mockReturnValue(mockMentor),
      bookingIntent: {
        set: vi.fn()
      }
    };

    mockRouter = {
      navigate: vi.fn()
    };

    await TestBed.configureTestingModule({
      imports: [BookingComponent],
      providers: [
        { provide: MentorRepository, useValue: mockMentorRepo },
        { provide: AppStore, useValue: mockStore },
        { provide: Router, useValue: mockRouter }
      ]
    }).compileComponents();

    fixture = TestBed.createComponent(BookingComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should initialize with selected mentor from store and compute price', () => {
    expect(component.mentor().id).toBe('m-123');
    // ratePerHour: 180 => (180 / 60) * 45 min = 135
    expect(component.calculatedPrice()).toBe(135);
  });

  it('should fallback to getFeaturedMentors when no mentor is selected in store', () => {
    mockStore.selectedMentor.mockReturnValue(null);
    const newFixture = TestBed.createComponent(BookingComponent);
    const newComponent = newFixture.componentInstance;
    newFixture.detectChanges();

    expect(mockMentorRepo.getFeaturedMentors).toHaveBeenCalled();
    expect(newComponent.mentor().id).toBe('m-123');
  });

  it('should set booking intent in store and navigate to payment on continue', () => {
    component.topic.set('High Throughput Kafka Pipelines');
    component.durationMinutes.set(60);
    // ratePerHour: 180 => (180 / 60) * 60 = 180

    component.onContinue();

    expect(mockStore.bookingIntent.set).toHaveBeenCalledWith(
      expect.objectContaining({
        mentorId: 'm-123',
        mentorName: 'Dr. Sarah Connor',
        topic: 'High Throughput Kafka Pipelines',
        durationMinutes: 60,
        price: 180
      })
    );
    expect(mockRouter.navigate).toHaveBeenCalledWith(['/mentee/payment']);
  });
});
