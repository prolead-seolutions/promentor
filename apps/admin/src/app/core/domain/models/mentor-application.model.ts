export interface MentorApplication {
  id: string;
  user_id: string;
  applicant_name?: string;
  fullName?: string;
  jobTitle?: string;
  applicant_email?: string;
  status: 'pending' | 'approved' | 'rejected';
  motivation: string;
  experience_summary: string;
  linkedin_url?: string;
  resume_url?: string;
  review_note?: string;
  reviewed_by?: string;
  reviewed_at?: string;
  created_at: string;
}
