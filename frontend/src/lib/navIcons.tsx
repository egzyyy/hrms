import {
  LayoutDashboard, Users, Calendar, Clock, Wallet, ClipboardCheck,
  Settings, Star, User, TrendingUp, type LucideIcon,
} from "lucide-react";

/** Maps the string icon names in the nav config to lucide components. */
export const NAV_ICONS: Record<string, LucideIcon> = {
  "layout-dashboard": LayoutDashboard,
  users: Users,
  calendar: Calendar,
  clock: Clock,
  wallet: Wallet,
  "clipboard-check": ClipboardCheck,
  settings: Settings,
  star: Star,
  user: User,
  "trending-up": TrendingUp,
};
