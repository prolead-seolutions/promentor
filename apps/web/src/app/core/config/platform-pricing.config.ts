/**
 * Single source of truth for platform pricing bands, guarantee wording,
 * and the transaction-split billing model across all public & mentor pages.
 */
export const PLATFORM_PRICING_CONFIG = {
  sessionPriceBand: '$120 – $280',
  sessionPriceSummary: '$120 – $280 per 45-min session (set by mentor)',
  guaranteeHeadline: '100% Satisfaction Money-Back Guarantee',
  guaranteeShort: '100% money-back satisfaction guarantee',
  subscriptionStory:
    'Zero platform subscriptions. Pay per session, mentor package, or live class on a transparent 85% Mentor / 15% Platform split.',
  masterclassPriceSummary: 'From $89 one-time · 100% money-back satisfaction guarantee'
} as const;
