---
name: Modern HRMS
colors:
  surface: '#f7f9fb'
  surface-dim: '#d8dadc'
  surface-bright: '#f7f9fb'
  surface-container-lowest: '#ffffff'
  surface-container-low: '#f2f4f6'
  surface-container: '#eceef0'
  surface-container-high: '#e6e8ea'
  surface-container-highest: '#e0e3e5'
  on-surface: '#191c1e'
  on-surface-variant: '#464555'
  inverse-surface: '#2d3133'
  inverse-on-surface: '#eff1f3'
  outline: '#777587'
  outline-variant: '#c7c4d8'
  surface-tint: '#4d44e3'
  primary: '#3525cd'
  on-primary: '#ffffff'
  primary-container: '#4f46e5'
  on-primary-container: '#dad7ff'
  inverse-primary: '#c3c0ff'
  secondary: '#505f76'
  on-secondary: '#ffffff'
  secondary-container: '#d0e1fb'
  on-secondary-container: '#54647a'
  tertiary: '#434950'
  on-tertiary: '#ffffff'
  tertiary-container: '#5a6168'
  on-tertiary-container: '#d6dce4'
  error: '#ba1a1a'
  on-error: '#ffffff'
  error-container: '#ffdad6'
  on-error-container: '#93000a'
  primary-fixed: '#e2dfff'
  primary-fixed-dim: '#c3c0ff'
  on-primary-fixed: '#0f0069'
  on-primary-fixed-variant: '#3323cc'
  secondary-fixed: '#d3e4fe'
  secondary-fixed-dim: '#b7c8e1'
  on-secondary-fixed: '#0b1c30'
  on-secondary-fixed-variant: '#38485d'
  tertiary-fixed: '#dde3eb'
  tertiary-fixed-dim: '#c1c7cf'
  on-tertiary-fixed: '#161c22'
  on-tertiary-fixed-variant: '#41474e'
  background: '#f7f9fb'
  on-background: '#191c1e'
  surface-variant: '#e0e3e5'
  text-primary: '#0F172A'
  success-bg: '#DCFCE7'
  success-text: '#16A34A'
  warning-bg: '#FEF3C7'
  warning-text: '#D97706'
  danger-bg: '#FEE2E2'
  danger-text: '#DC2626'
  info-bg: '#DBEAFE'
  info-text: '#2563EB'
typography:
  headline-lg:
    fontFamily: Inter
    fontSize: 24px
    fontWeight: '600'
    lineHeight: 32px
  headline-md:
    fontFamily: Inter
    fontSize: 18px
    fontWeight: '600'
    lineHeight: 28px
  headline-sm:
    fontFamily: Inter
    fontSize: 16px
    fontWeight: '600'
    lineHeight: 24px
  kpi-value:
    fontFamily: Inter
    fontSize: 32px
    fontWeight: '700'
    lineHeight: 40px
  body-base:
    fontFamily: Inter
    fontSize: 14px
    fontWeight: '400'
    lineHeight: 20px
  label-md:
    fontFamily: Inter
    fontSize: 13px
    fontWeight: '500'
    lineHeight: 18px
  label-sm:
    fontFamily: Inter
    fontSize: 12px
    fontWeight: '500'
    lineHeight: 16px
  headline-lg-mobile:
    fontFamily: Inter
    fontSize: 20px
    fontWeight: '600'
    lineHeight: 28px
rounded:
  sm: 0.25rem
  DEFAULT: 0.5rem
  md: 0.75rem
  lg: 1rem
  xl: 1.5rem
  full: 9999px
spacing:
  sidebar-width: 240px
  topbar-height: 64px
  gutter: 24px
  page-padding: 32px
  card-gap: 24px
  grid-unit: 8px
---

## Brand & Style

The design system is built for a **Modern Corporate SaaS** environment, focusing on efficiency, trust, and clarity. It balances a professional, institutional feel with the approachability of a contemporary web application. The target audience includes HR Administrators, Managers, and Employees who require a tool that feels reliable and easy to navigate during their daily workflows.

The design style is **Corporate / Modern**, characterized by:
- **Clean SaaS Aesthetics:** Heavy use of whitespace and a structured layout to reduce cognitive load.
- **Functional Minimalism:** White cards on a light slate background to create clear content separation without harsh borders.
- **Systematic Clarity:** A "Status-driven UI" where color-coded pill chips provide immediate visual cues for workflow states.
- **Professional Polish:** High-quality typography (Inter) and subtle shadows to provide depth and hierarchy without distracting the user.

## Colors

The color palette is rooted in the **Slate** scale for the interface structure and **Indigo** for primary actions and branding. 

- **Primary (Indigo):** Used for primary buttons, active navigation states, and focus rings. It signifies action and importance.
- **Neutral (Slate 50):** The base background color for the application canvas, providing a soft alternative to pure white.
- **Surface (White):** Used for cards, tables, and modals to create a "layered" effect against the neutral background.
- **Status Colors:** These are paired (bg/text) for maximum legibility in pill-shaped chips.
    - **Success:** Green for "Approved" or "Present."
    - **Warning:** Amber for "Pending."
    - **Danger:** Red for "Rejected" or "Absent."
    - **Info:** Blue for "On Leave" or "Informational."

## Typography

The typography system uses **Inter** exclusively to maintain a utilitarian and professional feel. 

- **Hierarchy:** Page titles use `headline-lg`, while card and section titles use `headline-md` or `headline-sm`.
- **Dashboards:** KPI numbers utilize `kpi-value` to ensure critical metrics are the first thing a user sees.
- **Labels:** Meta-data and form labels use `label-md` or `label-sm` with the secondary text color (Slate 500) to create a clear distinction from primary data.
- **Scale:** On mobile devices, page titles scale down to `headline-lg-mobile` to preserve screen real estate.

## Layout & Spacing

The layout uses a **Fluid Grid** approach within a controlled app shell. The content is contained within a maximum width of approximately 1200px on desktop to ensure optimal line lengths for data tables.

- **App Shell:** A fixed 240px white sidebar contains the primary navigation. The top bar is 64px high and contains breadcrumbs and user utilities.
- **Spacing Rhythm:** An 8px linear scale is used for all internal padding and margins.
- **Grid:** Use a 12-column grid for dashboard layouts. KPI cards should typically span 3 columns each (4 cards per row).
- **Responsive Behavior:** 
    - **Desktop (≥1280px):** Full layout with expanded sidebar.
    - **Tablet (768px - 1279px):** Sidebar collapses to icons only; page padding reduces to 24px.
    - **Mobile (<768px):** Sidebar becomes a hamburger menu/drawer. Data tables reflow into stacked card components.

## Elevation & Depth

This design system uses **Tonal Layers** and **Ambient Shadows** to communicate hierarchy.

- **Base Layer:** The Slate 50 background acts as the canvas.
- **Surface Layer:** Cards and Modals are pure white (#FFFFFF). 
- **Shadows:** Cards use a very subtle shadow (`0 1px 3px rgba(0,0,0,0.06)`) to lift them slightly from the slate background without creating heavy visual noise. 
- **Interactive Layers:** Modals, dropdowns, and popovers use a more pronounced shadow to indicate they are higher in the Z-axis and require immediate user attention.
- **Borders:** Low-contrast outlines (Slate 200) are used for dividers, input fields, and card borders to provide structure without the weight of a shadow.

## Shapes

The shape language is **Rounded**, reflecting a modern and approachable SaaS aesthetic.

- **Cards:** Use a consistent 12px radius (`rounded-lg` in this system) to create a soft, friendly container for data.
- **Buttons & Inputs:** Use a slightly tighter 8px radius for a more precise, tool-like feel.
- **Status Chips:** These are **Pill-shaped** (fully rounded) to differentiate them from interactive buttons or layout containers.

## Components

### Buttons
- **Primary:** Solid Indigo background with white text. Height 40px.
- **Secondary:** Outline style with Slate 200 border and Slate 900 text.
- **Destructive:** Red text or background for irreversible actions like "Delete Employee."

### Status Chips
- Pill-shaped with a 12px font size. They must use the tinted background and high-contrast text defined in the color section (e.g., Pending: Amber text on light Amber background).

### Sidebar
- 240px width, fixed position. Features role-scoped navigation items with 20px icons and a user profile card at the bottom. Active items should use the Primary Indigo for the icon or a subtle left-edge accent.

### KPI Cards
- White cards containing a 40px tinted square icon, a `kpi-value` bold number, and a `label-sm` caption. Optional trend indicators (e.g., +12%) should follow Success/Danger color logic.

### Data Tables
- **Header:** Slate 50 background with `label-sm` semibold text.
- **Rows:** 48–56px height. Use zebra striping or hover highlights (Slate 50) for readability.
- **Actions:** Right-aligned icons or a "More" vertical ellipsis menu.

### Input Fields
- 40px height with a Slate 200 border. Validation messages appear immediately below the input in Danger red. Labels are `label-md` and positioned above the field.

### Modals & Drawers
- **Modals:** Centered for short, high-impact tasks (e.g., Run Payroll confirmation).
- **Drawers:** Slide in from the right for complex forms (e.g., Add Employee) to maintain context of the underlying list.