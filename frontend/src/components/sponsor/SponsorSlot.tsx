import { type SponsorSlot as Slot } from '@/lib/sponsors';
import { type SponsorCardVariant } from './SponsorCard';

interface SponsorSlotProps {
  slot: Slot;
  variant?: SponsorCardVariant;
  className?: string;
}

// Sponsor slots are disabled in this build: render nothing and fetch nothing.
export default function SponsorSlot(_props: SponsorSlotProps) {
  return null;
}
