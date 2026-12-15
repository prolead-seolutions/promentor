import * as fs from 'node:fs';
import * as path from 'node:path';
import { LEGAL_TERMS_VERSION } from './legal.config';

function extractGoStructJsonFields(goSource: string, structName: string): string[] {
  const structRegex = new RegExp(`type\\s+${structName}\\s+struct\\s*\\{([\\s\\S]*?)\\}`, 'm');
  const match = goSource.match(structRegex);
  if (!match) return [];
  const fields: string[] = [];
  const tagRegex = /`json:"([^",]+)(?:,omitempty)?"`/g;
  let m: RegExpExecArray | null;
  while ((m = tagRegex.exec(match[1])) !== null) {
    fields.push(m[1]);
  }
  return fields.sort();
}

describe('Client/API Payload Contracts', () => {
  const userDomainPath = path.resolve(
    __dirname,
    '../../../../../../backend/internal/user/domain/user.go'
  );
  const goSource = fs.readFileSync(userDomainPath, 'utf8');

  it('RegisterRequest schema matches client /auth/register payload fields exactly', () => {
    const backendFields = extractGoStructJsonFields(goSource, 'RegisterRequest');
    const clientFields = [
      'email',
      'first_name',
      'last_name',
      'password',
      'role',
      'terms_accepted_at',
      'terms_version'
    ].sort();
    expect(backendFields).toEqual(clientFields);
    expect(LEGAL_TERMS_VERSION).toBe('2026.12');
  });

  it('ApplyMentorRequest schema matches client /users/me/apply-mentor payload fields exactly', () => {
    const backendFields = extractGoStructJsonFields(goSource, 'ApplyMentorRequest');
    const clientFields = [
      'company',
      'current_role',
      'experience_summary',
      'hourly_rate_cents',
      'kyc_document_id',
      'linkedin_url',
      'mentoring_areas',
      'mentoring_style',
      'min_notice',
      'motivation',
      'payout_account',
      'reference_contact',
      'resume_url',
      'weekly_commitment'
    ].sort();
    expect(backendFields).toEqual(clientFields);
  });
});
