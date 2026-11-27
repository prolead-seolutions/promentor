export interface PageSection {
  id?: string;
  page_key: string;
  section_key: string;
  title: string;
  subtitle: string;
  kicker: string;
  badge: string;
  content_json: string;
  order_index: number;
  is_active: boolean;
  updated_at?: string;
}

export interface CmsHeroContent {
  highlight?: string;
  primary_cta_text?: string;
  primary_cta_link?: string;
  secondary_cta_text?: string;
  secondary_cta_link?: string;
  badges?: string[];
  trust_points?: string[];
}

export interface CmsMarqueeContent {
  items?: string[];
}

export interface CmsStatsItem {
  number: string;
  label: string;
  subtext?: string;
}

export interface CmsStatsContent {
  stats?: CmsStatsItem[];
}

export interface CmsStepItem {
  num: string;
  title: string;
  desc?: string;
  tag?: string;
  subtitle?: string;
  points?: string[];
  artifactName?: string;
  artifactDesc?: string;
}

export interface CmsStepsContent {
  steps?: CmsStepItem[];
  mentee_label?: string;
  mentor_label?: string;
}

export interface CmsComparisonRow {
  dimension?: string;
  adhoc?: string;
  coaching?: string;
  promentor?: string;
  feature?: string;
  courses?: string;
}

export interface CmsCompareContent {
  comparisons?: CmsComparisonRow[];
}

export interface CmsFaqItem {
  q?: string;
  a?: string;
  question?: string;
  answer?: string;
  open?: boolean;
}

export interface CmsFaqContent {
  faqs?: CmsFaqItem[];
}

export interface CmsPricingPlan {
  id?: string;
  name: string;
  price: string;
  interval?: string;
  period?: string;
  tagline?: string;
  badge?: string;
  badgeClass?: string;
  popular?: boolean;
  features: string[];
  ctaText?: string;
  ctaLink?: string;
}

export interface CmsPricingPlansContent {
  plans?: CmsPricingPlan[];
}

export interface CmsMatrixRow {
  name: string;
  category?: string;
  p1: string;
  p2: string;
  p3: string;
}

export interface CmsMatrixContent {
  rows?: CmsMatrixRow[];
}

export interface CmsReimburseContent {
  template_subject?: string;
  template_body?: string;
}

export interface CmsTestimonialItem {
  quote: string;
  author: string;
  role: string;
}

export interface CmsTestimonialsContent {
  items?: CmsTestimonialItem[];
}

export interface CmsGeneralCtaContent {
  cta_text?: string;
  cta_link?: string;
  primary_cta_text?: string;
  primary_cta_link?: string;
  secondary_cta_text?: string;
  secondary_cta_link?: string;
  secondary_text?: string;
  secondary_link?: string;
  badge?: string;
  highlight?: string;
  rate_info?: string;
  features?: string[];
}
