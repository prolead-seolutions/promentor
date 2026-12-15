export type ProgramType = 'class' | 'certification' | 'cohort';

export interface ProgramModule {
  week: number;
  title: string;
  description?: string;
}

export interface CohortProgram {
  id: string;
  mentor_id?: string;
  mentor_name?: string;
  program_type: ProgramType;
  title: string;
  slug: string;
  description: string;
  role_track: string;
  duration_weeks: number;
  price_cents: number;
  billing_interval: 'one_time' | 'monthly' | string;
  max_participants: number;
  start_date: string;
  end_date: string;
  status: string;
  curriculum_json: string;
  certificate_title?: string;
  is_certified: boolean;
  created_at?: string;
}

export interface CreateProgramPayload {
  title: string;
  program_type: ProgramType;
  role_track: string;
  duration_weeks: number;
  price_cents: number;
  billing_interval: 'one_time' | 'monthly';
  max_participants: number;
  start_date: string;
  description: string;
  curriculum_json?: string;
  certificate_title?: string;
  is_certified?: boolean;
}

export interface CohortEnrollment {
  id: string;
  cohort_id: string;
  user_id: string;
  status: 'enrolled' | 'pending_approval' | 'completed' | 'dropped' | string;
  progress_percent: number;
  completed_modules: number;
  total_modules: number;
  enrolled_at: string;
  completed_at?: string;
}

export interface ProgramEnrollmentWithUser extends CohortEnrollment {
  user_name: string;
  user_email: string;
}

export interface VerifiedCertificate {
  id: string;
  title: string;
  category: string;
  issuer_name: string;
  verification_hash: string;
  score_percent: number;
  skill_tags: string[];
  verification_url: string;
  linkedin_share_url: string;
  issued_at: string;
}
