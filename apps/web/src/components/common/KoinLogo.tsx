import React, { useId } from 'react';

export interface KoinLogoProps extends React.SVGProps<SVGSVGElement> {
  size?: number | string;
  variant?: 'gold-3d' | 'emerald-3d' | 'bicolor-3d' | 'proof-flat' | 'theme';
  showWordmark?: boolean;
}

/**
 * KoinLogo — K-Prism (Multi-Profile Geometric Blades)
 * Three interlocking vector blades representing independent profiles,
 * real-time multi-currency flow, and sub-3-second transaction velocity.
 */
export const KoinLogo: React.FC<KoinLogoProps> = ({
  size = 36,
  variant = 'gold-3d',
  showWordmark = false,
  className = '',
  ...props
}) => {
  const uid = useId().replace(/:/g, '');
  const pillarId = `kp-pil-${uid}`;
  const upperId = `kp-up-${uid}`;
  const lowerId = `kp-dn-${uid}`;

  const isEmerald = variant === 'emerald-3d';
  const isBicolor = variant === 'bicolor-3d';
  const isFlat = variant === 'proof-flat' || variant === 'theme';

  const palette = isEmerald
    ? { hi: '#A7F3D0', mid: '#10B981', lo: '#047857' }
    : { hi: '#FEF08A', mid: '#F59E0B', lo: '#B45309' };

  const upperStops = isBicolor
    ? { start: '#10B981', end: '#A7F3D0' }
    : { start: palette.mid, end: palette.hi };

  const logoSvg = (
    <svg
      width={size}
      height={size}
      viewBox="0 0 100 100"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className={`shrink-0 select-none ${className}`}
      aria-label="Koin"
      {...props}
    >
      {!isFlat && (
        <defs>
          <linearGradient id={pillarId} x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stopColor={palette.hi} />
            <stop offset="50%" stopColor={palette.mid} />
            <stop offset="100%" stopColor={palette.lo} />
          </linearGradient>
          <linearGradient id={upperId} x1="0%" y1="100%" x2="100%" y2="0%">
            <stop offset="0%" stopColor={upperStops.start} />
            <stop offset="100%" stopColor={upperStops.end} />
          </linearGradient>
          <linearGradient id={lowerId} x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stopColor={palette.lo} />
            <stop offset="100%" stopColor={palette.mid} />
          </linearGradient>
        </defs>
      )}

      {/* Layer 1: Beveled Vertical Pillar */}
      <path
        d="M 18 19 L 34 13 V 81 L 18 87 Z"
        fill={isFlat ? 'hsl(var(--primary))' : `url(#${pillarId})`}
      />

      {/* Layer 2: Descending Ribbon Blade */}
      <path
        d="M 34 46 L 83 86 H 64 L 34 60 Z"
        fill={isFlat ? 'hsl(var(--primary) / 0.78)' : `url(#${lowerId})`}
      />

      {/* Intersection Fold Shadow */}
      <polygon
        points="34,46 48,57.5 34,60"
        fill="#000000"
        fillOpacity={isFlat ? 0.24 : 0.34}
      />

      {/* Layer 3: Ascending Ribbon Blade */}
      <path
        d="M 34 56 L 65 14 H 83 L 47 58 Z"
        fill={isFlat ? 'hsl(var(--primary))' : `url(#${upperId})`}
      />
    </svg>
  );

  if (!showWordmark) {
    return logoSvg;
  }

  return (
    <div className="flex items-center gap-2.5">
      {logoSvg}
      <span className="font-bold tracking-tight text-foreground text-lg">Koin</span>
    </div>
  );
};
