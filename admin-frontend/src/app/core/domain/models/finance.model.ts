export interface PlatformFinancialOverview {
  totalEscrowCents: number;
  pendingPayoutsCents: number;
  monthlyVolumeCents: number;
  netRevenueCents: number;
  currency: string;
}

export interface EscrowHold {
  sessionId: string;
  amountCents: number;
  currency: string;
  heldUntil: string;
  status: 'held' | 'released' | 'refunded' | 'disputed';
  mentorName: string;
  menteeName: string;
}
