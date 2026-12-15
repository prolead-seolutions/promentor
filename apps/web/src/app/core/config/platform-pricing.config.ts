/**
 * Single source of truth for platform pricing bands, guarantee wording,
 * L&D reimbursement email template, and the transaction-split billing model
 * across all public, mentee, and mentor pages.
 */
const SESSION_PRICE_BAND = '$120 – $280';
const GUARANTEE_HEADLINE = '100% Satisfaction Money-Back Guarantee';
const GUARANTEE_SHORT = '100% money-back satisfaction guarantee';
const SUBSCRIPTION_STORY =
  'Zero platform subscriptions. Pay per session, mentor package, or live class on a transparent 85% Mentor / 15% Platform split (70% / 30% on self-paced masterclasses).';

export const PLATFORM_PRICING_CONFIG = {
  sessionPriceBand: SESSION_PRICE_BAND,
  sessionPriceSummary: `${SESSION_PRICE_BAND} per 45-min session (set by mentor)`,
  masterclassStartingPrice: 'From $89',
  masterclassPriceSummary: `From $89 one-time · ${GUARANTEE_SHORT}`,
  masterclassGuaranteeDays: 0,
  hasMonthlyPlan: false,
  guaranteePercent: '100%',
  guaranteeBadgeLabel: 'Money-Back Guarantee',
  guaranteeHeadline: GUARANTEE_HEADLINE,
  guaranteeShort: GUARANTEE_SHORT,
  guaranteeFaqQuestion: `What is the ${GUARANTEE_HEADLINE}?`,
  guaranteeFaqAnswer:
    `Every 1:1 session and masterclass is covered by our ${GUARANTEE_HEADLINE}: if your session or class does not deliver actionable clarity, contact us within 48 hours for a rematch with another verified mentor or a full refund.`,
  mentorSessionKeepPct: '85%',
  mentorMasterclassKeepPct: '70%',
  mentorSplitSummary: '85% on 1:1 sessions & 70% on masterclasses',
  subscriptionStory: SUBSCRIPTION_STORY,
  ldTemplate: {
    template_subject: 'L&D Budget Pre-Approval: Technical Architecture Mentorship via ProMentor',
    template_body: `Hi [Manager Name],

I would like approval to use part of my annual professional development / L&D stipend for 1:1 technical mentorship on ProMentor.

I will work directly with a verified Staff/Director-level mentor on system architecture reviews, technical RFC trade-offs, and concrete engineering deliverables.

Estimated Cost: ${SESSION_PRICE_BAND} per 45-minute 1:1 session (set by mentor; ${SUBSCRIPTION_STORY})

Every session generates an itemized business invoice with company legal name and Tax/VAT ID for direct expense reimbursement, backed by a ${GUARANTEE_HEADLINE}.

Best regards,
[Your Name]`
  }
} as const;
