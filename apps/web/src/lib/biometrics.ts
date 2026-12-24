/**
 * MOB-04: Platform biometric unlock helper (WebAuthn platform authenticator / Android biometric bridge).
 * Falls back safely to PIN authentication when unavailable or cancelled.
 */

const BIOMETRIC_CRED_PREFIX = 'koin_bio_cred_';

function bufferToBase64Url(buf: ArrayBuffer): string {
  const bytes = new Uint8Array(buf);
  let binary = '';
  for (let i = 0; i < bytes.byteLength; i++) {
    binary += String.fromCharCode(bytes[i]);
  }
  return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

function base64UrlToBuffer(value: string): ArrayBuffer {
  const padded = value.replace(/-/g, '+').replace(/_/g, '/') + '==='.slice((value.length + 3) % 4);
  const binary = atob(padded);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i);
  }
  return bytes.buffer;
}

export async function isBiometricsAvailable(): Promise<boolean> {
  if (typeof window === 'undefined' || !window.PublicKeyCredential) {
    return false;
  }
  try {
    return await PublicKeyCredential.isUserVerifyingPlatformAuthenticatorAvailable();
  } catch {
    return false;
  }
}

export function hasEnrolledBiometric(profileId: string): boolean {
  if (typeof window === 'undefined') return false;
  return Boolean(localStorage.getItem(`${BIOMETRIC_CRED_PREFIX}${profileId}`));
}

export async function enrollBiometric(profileId: string, profileName: string): Promise<boolean> {
  const available = await isBiometricsAvailable();
  if (!available) return false;

  try {
    const challenge = crypto.getRandomValues(new Uint8Array(32));
    const userId = new TextEncoder().encode(profileId);
    const cred = (await navigator.credentials.create({
      publicKey: {
        challenge,
        rp: { name: 'Koin' },
        user: {
          id: userId,
          name: profileName || profileId,
          displayName: profileName || 'Perfil Koin',
        },
        pubKeyCredParams: [
          { type: 'public-key', alg: -7 }, // ES256
          { type: 'public-key', alg: -257 }, // RS256
        ],
        authenticatorSelection: {
          authenticatorAttachment: 'platform',
          userVerification: 'required',
          residentKey: 'preferred',
        },
        timeout: 60000,
      },
    })) as PublicKeyCredential | null;

    if (!cred) return false;
    localStorage.setItem(`${BIOMETRIC_CRED_PREFIX}${profileId}`, bufferToBase64Url(cred.rawId));
    return true;
  } catch {
    return false;
  }
}

export async function verifyBiometric(profileId: string): Promise<boolean> {
  const available = await isBiometricsAvailable();
  if (!available) return false;

  const stored = localStorage.getItem(`${BIOMETRIC_CRED_PREFIX}${profileId}`);
  if (!stored) return false;

  try {
    const challenge = crypto.getRandomValues(new Uint8Array(32));
    const assertion = await navigator.credentials.get({
      publicKey: {
        challenge,
        allowCredentials: [
          {
            type: 'public-key',
            id: base64UrlToBuffer(stored),
          },
        ],
        userVerification: 'required',
        timeout: 60000,
      },
    });
    return Boolean(assertion);
  } catch {
    return false;
  }
}

export function clearBiometricEnrollment(profileId: string): void {
  if (typeof window === 'undefined') return;
  localStorage.removeItem(`${BIOMETRIC_CRED_PREFIX}${profileId}`);
}
