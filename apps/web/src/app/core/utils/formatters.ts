/**
 * Shared formatting and greeting helpers to keep dates, times, money, and greetings
 * consistent across both the mentee and mentor portals.
 */

export function getTimeGreeting(timezone?: string): string {
  const tz = timezone?.trim() || Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
  let hour = new Date().getHours();
  try {
    const parts = new Intl.DateTimeFormat('en-US', {
      hour: 'numeric',
      hour12: false,
      timeZone: tz,
    }).formatToParts(new Date());
    const hourPart = parts.find((p) => p.type === 'hour');
    if (hourPart) {
      const parsed = parseInt(hourPart.value, 10);
      if (!Number.isNaN(parsed)) {
        hour = parsed === 24 ? 0 : parsed;
      }
    }
  } catch {
    // Fallback to browser local hour if timezone string is invalid
  }
  if (hour < 12) return 'morning';
  if (hour < 18) return 'afternoon';
  return 'evening';
}

export function formatSessionDate(dateInput: Date | string | number | null | undefined): string {
  if (dateInput === null || dateInput === undefined || dateInput === '') return '';
  const d = dateInput instanceof Date ? dateInput : new Date(dateInput);
  if (Number.isNaN(d.getTime())) return String(dateInput);
  const weekday = new Intl.DateTimeFormat('en-US', { weekday: 'short' }).format(d);
  const day = new Intl.DateTimeFormat('en-US', { day: 'numeric' }).format(d);
  const month = new Intl.DateTimeFormat('en-US', { month: 'short' }).format(d);
  const year = new Intl.DateTimeFormat('en-US', { year: 'numeric' }).format(d);
  return `${weekday}, ${day} ${month} ${year}`;
}

export function formatTime12h(timeInput: string | Date | null | undefined): string {
  if (!timeInput) return '';
  if (timeInput instanceof Date) {
    if (Number.isNaN(timeInput.getTime())) return '';
    return new Intl.DateTimeFormat('en-US', {
      hour: 'numeric',
      minute: '2-digit',
      hour12: true,
    }).format(timeInput);
  }
  const str = String(timeInput).trim();
  // Handle ranges like "09:00-17:00" or "09:00 - 17:00" or "09:00–17:00"
  const rangeMatch = str.match(/^(\d{1,2}:\d{2}(?::\d{2})?)\s*[-–]\s*(\d{1,2}:\d{2}(?::\d{2})?)$/);
  if (rangeMatch) {
    return `${formatTime12h(rangeMatch[1])} - ${formatTime12h(rangeMatch[2])}`;
  }
  const hhmm = str.match(/^(\d{1,2}):(\d{2})(?::\d{2})?$/);
  if (hhmm) {
    const h24 = parseInt(hhmm[1], 10);
    const min = hhmm[2];
    const period = h24 >= 12 ? 'PM' : 'AM';
    const h12 = h24 % 12 === 0 ? 12 : h24 % 12;
    return `${h12}:${min} ${period}`;
  }
  // Try ISO date string
  const parsed = new Date(str);
  if (!Number.isNaN(parsed.getTime())) {
    return new Intl.DateTimeFormat('en-US', {
      hour: 'numeric',
      minute: '2-digit',
      hour12: true,
    }).format(parsed);
  }
  return str;
}

export function formatMoney(
  amount: number | null | undefined,
  opts?: { isBalance?: boolean; isCents?: boolean }
): string {
  const raw = Number(amount ?? 0);
  const value = opts?.isCents ? raw / 100 : raw;
  const decimals = opts?.isBalance ? 2 : 0;
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
    minimumFractionDigits: decimals,
    maximumFractionDigits: decimals,
  }).format(Number.isFinite(value) ? value : 0);
}
