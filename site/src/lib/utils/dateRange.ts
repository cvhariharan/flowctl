export const MAX_CUSTOM_RANGE_DAYS = 31;

const pad = (n: number) => String(n).padStart(2, '0');

export function toDateInput(date: Date): string {
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

export function fromDateInput(value: string): Date {
  const [year, month, day] = value.split('-').map(Number);
  return new Date(year, month - 1, day);
}

export function addDays(value: string, days: number): string {
  const date = fromDateInput(value);
  date.setDate(date.getDate() + days);
  return toDateInput(date);
}

export function dateInputBounds(from: string, to: string): { from: Date; to: Date } {
  return { from: fromDateInput(from), to: fromDateInput(addDays(to, 1)) };
}

export function formatDateInputRange(from: string, to: string): string {
  const format = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric', year: 'numeric' });
  return format.formatRange(fromDateInput(from), fromDateInput(to));
}
