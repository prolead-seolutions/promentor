import { Component, inject, signal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AppStore } from '@presentation/state/app.store';
import { User } from '@core/domain/models/user.model';

interface GoalOption {
  id: string;
  title: string;
  subtitle: string;
}

interface PrefOption {
  id: string;
  title: string;
  subtitle: string;
}

@Component({
  selector: 'app-onboarding',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './onboarding.component.html',
  styleUrl: './onboarding.component.scss'
})
export class OnboardingComponent {
  private readonly router = inject(Router);
  private readonly store = inject(AppStore);

  currentStep = signal<number>(1);

  // Step 1 Goals
  goalsList: GoalOption[] = [
    { id: 'promote', title: 'Get promoted', subtitle: 'Make the case, land the role' },
    { id: 'lead', title: 'Lead a team', subtitle: 'Step into management well' },
    { id: 'switch', title: 'Switch tracks', subtitle: 'Change function or industry' },
    { id: 'ship', title: 'Ship a 0-to-1', subtitle: 'Launch something new' },
    { id: 'raise', title: 'Raise or sell', subtitle: 'Fundraising, GTM, deals' },
    { id: 'exec', title: 'Executive presence', subtitle: 'Influence at the top table' }
  ];
  selectedGoalIds: string[] = ['promote'];

  // Step 2 Context
  currentRole = 'Product Lead';
  company = 'Northstar';
  challenge = 'Making the case for a step up to Director while my org is reorganising.';

  // Step 3 Preferences
  prefList: PrefOption[] = [
    { id: 'candid', title: 'Direct & candid', subtitle: 'Tell me straight' },
    { id: 'coach', title: 'Coaching style', subtitle: "Ask, don't tell" },
    { id: 'evenings', title: 'Evenings', subtitle: 'After 5pm works best' },
    { id: 'mornings', title: 'Mornings', subtitle: 'Before the day starts' }
  ];
  selectedPrefIds: string[] = ['candid', 'evenings'];

  isGoalSelected(id: string): boolean {
    return this.selectedGoalIds.includes(id);
  }

  toggleGoal(id: string): void {
    if (this.selectedGoalIds.includes(id)) {
      this.selectedGoalIds = this.selectedGoalIds.filter(g => g !== id);
    } else {
      if (this.selectedGoalIds.length < 3) {
        this.selectedGoalIds.push(id);
      }
    }
  }

  isPrefSelected(id: string): boolean {
    return this.selectedPrefIds.includes(id);
  }

  togglePref(id: string): void {
    if (this.selectedPrefIds.includes(id)) {
      this.selectedPrefIds = this.selectedPrefIds.filter(p => p !== id);
    } else {
      this.selectedPrefIds.push(id);
    }
  }

  goToStep(step: number): void {
    this.currentStep.set(step);
  }

  finishOnboarding(): void {
    const goals = this.goalsList.filter(g => this.selectedGoalIds.includes(g.id)).map(g => g.title);
    this.store.currentUser.update((u: User) => ({
      ...u,
      roleTitle: this.currentRole,
      company: this.company,
      goals: goals.length > 0 ? goals : ['Director Promotion']
    }));
    this.router.navigate(['/mentee/ai-match']);
  }
}
