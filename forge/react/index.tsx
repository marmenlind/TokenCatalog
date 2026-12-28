import { useId, useLayoutEffect, useRef } from 'react';
import type { ComponentPropsWithoutRef, ComponentPropsWithRef, CSSProperties, ReactNode } from 'react';
import { materialSymbolPaths } from './material-symbols.js';

export type MaterialSymbolName = keyof typeof materialSymbolPaths;
export type MaterialSymbolProps = ComponentPropsWithRef<'svg'> & { name: MaterialSymbolName };

export function MaterialSymbol({ name, className = '', ...props }: MaterialSymbolProps) {
  const filledName = `${name}_filled`;
  const filled = Object.hasOwn(materialSymbolPaths, filledName) ? materialSymbolPaths[filledName as MaterialSymbolName] : undefined;
  return <svg aria-hidden="true" focusable="false" width="24" height="24" viewBox="0 -960 960 960" fill="currentColor"
    {...props} className={`tokens-material-symbol ${className}`.trim()} data-material-symbol={name}>
    <path data-symbol-variant="outlined" d={materialSymbolPaths[name]} transform={name === 'star' ? 'translate(0 -56.5)' : undefined} />
    {filled && <path data-symbol-variant="filled" d={filled} />}
  </svg>;
}

type Size = 'xsmall' | 'small' | 'medium' | 'large' | 'xlarge';
type Shape = 'round' | 'square';
type NativeButton = ComponentPropsWithRef<'button'>;
type ButtonAppearance = { size?: Size; shape?: Shape; pressed?: boolean };

export type BadgeProps = Omit<ComponentPropsWithRef<'span'>, 'children' | 'content'> & {
  variant?: 'small' | 'labeled';
  content?: string | number;
};

function badgeContent(raw?: string | number): string {
  const content = raw == null ? '' : String(raw).trim();
  if (/^\d+$/u.test(content) && Number(content) > 999) return '999+';
  const chars = Array.from(content);
  return chars.length > 4 ? chars.slice(0, 4).join('') : content;
}

export function Badge({ variant = 'small', content, className = '', ...props }: BadgeProps) {
  const text = variant === 'labeled' ? badgeContent(content) : '';
  return <span
    {...props}
    className={`md-badge ${className}`.trim()}
    data-variant={variant}
    data-characters={String(Array.from(text).length)}
    aria-hidden="true"
  >{text}</span>;
}

export function BadgeAnchor({ className = '', children, ...props }: ComponentPropsWithRef<'span'>) {
  return <span {...props} className={`md-badge-anchor ${className}`.trim()}>{children}</span>;
}

export type DividerProps = ComponentPropsWithRef<'hr'> & {
  inset?: 'full' | 'true' | 'middle';
};

export function Divider({ inset = 'full', className = '', ...props }: DividerProps) {
  return <hr {...props} className={`md-divider ${className}`.trim()} data-inset={inset} />;
}

const INITIAL_LOADING_PATHS = {
  indeterminate: 'M0.203142,0.322929C0.224439,0.317678 0.238819,0.297801 0.237144,0.275930C0.236582,0.268585 0.236020,0.261240 0.235457,0.253895C0.234035,0.235330 0.232614,0.216764 0.231192,0.198199C0.228646,0.164948 0.261971,0.140633 0.292858,0.153206C0.310194,0.160262 0.327530,0.167319 0.344866,0.174375C0.351736,0.177172 0.358606,0.179968 0.365477,0.182765C0.385793,0.191035 0.409111,0.183406 0.420611,0.164728C0.424473,0.158455 0.428336,0.152182 0.432198,0.145910C0.441960,0.130054 0.451722,0.114199 0.461485,0.098344C0.478969,0.069946 0.520221,0.069863 0.537820,0.098190C0.547697,0.114088 0.557574,0.129987 0.567452,0.145885C0.571366,0.152186 0.575281,0.158487 0.579195,0.164788C0.590771,0.183420 0.614119,0.190954 0.634402,0.182603C0.641213,0.179798 0.648025,0.176994 0.654837,0.174189C0.672054,0.167100 0.689272,0.160011 0.706489,0.152922C0.737326,0.140225 0.770748,0.164405 0.768336,0.197666C0.766982,0.216334 0.765628,0.235002 0.764274,0.253669C0.763737,0.261068 0.763201,0.268466 0.762664,0.275865C0.761077,0.297742 0.775537,0.317561 0.796856,0.322727C0.804015,0.324462 0.811174,0.326196 0.818333,0.327931C0.836429,0.332316 0.854525,0.336701 0.872621,0.341086C0.905032,0.348940 0.917858,0.388147 0.896356,0.413638C0.884288,0.427944 0.872220,0.442251 0.860152,0.456557C0.855369,0.462228 0.850587,0.467898 0.845804,0.473568C0.831661,0.490334 0.831710,0.514868 0.845920,0.531577C0.850692,0.537189 0.855465,0.542800 0.860237,0.548412C0.872300,0.562596 0.884362,0.576780 0.896425,0.590964C0.918030,0.616368 0.905361,0.655627 0.872982,0.663611C0.854810,0.668092 0.836637,0.672573 0.818465,0.677054C0.811262,0.678830 0.804060,0.680605 0.796858,0.682381C0.775561,0.687633 0.761181,0.707510 0.762855,0.729381C0.763418,0.736726 0.763980,0.744070 0.764543,0.751415C0.765965,0.769981 0.767386,0.788546 0.768808,0.807112C0.771354,0.840363 0.738029,0.864677 0.707142,0.852105C0.682935,0.842252 0.658729,0.832399 0.634523,0.822546C0.614207,0.814276 0.590889,0.821904 0.579389,0.840583C0.565764,0.862711 0.552140,0.884839 0.538515,0.906967C0.530964,0.919231 0.518979,0.926215 0.506381,0.927909C0.489810,0.930137 0.472178,0.923213 0.462180,0.907120C0.448388,0.884921 0.434596,0.862722 0.420805,0.840523C0.409229,0.821891 0.385881,0.814356 0.365598,0.822708C0.358786,0.825512 0.351975,0.828317 0.345163,0.831122C0.327946,0.838211 0.310728,0.845300 0.293511,0.852389C0.262674,0.865086 0.229252,0.840906 0.231664,0.807644C0.233018,0.788977 0.234372,0.770309 0.235726,0.751642C0.236263,0.744243 0.236799,0.736844 0.237336,0.729446C0.238923,0.707568 0.224463,0.687749 0.203144,0.682584C0.195985,0.680849 0.188826,0.679114 0.181667,0.677379C0.163571,0.672995 0.145475,0.668610 0.127379,0.664225C0.094968,0.656371 0.082141,0.617164 0.103644,0.591673C0.115712,0.577366 0.127780,0.563060 0.139848,0.548753C0.144631,0.543083 0.149413,0.537413 0.154196,0.531743C0.168339,0.514976 0.168290,0.490443 0.154080,0.473733C0.149307,0.468122 0.144535,0.462510 0.139763,0.456899C0.127700,0.442715 0.115638,0.428530 0.103575,0.414346C0.081970,0.388942 0.094639,0.349684 0.127018,0.341700C0.145190,0.337219 0.163363,0.332738 0.181535,0.328257C0.188737,0.326481 0.195940,0.324705 0.203142,0.322929Z',
  determinate: 'M0.950099,0.499868C0.950085,0.511020 0.951528,0.522159 0.954428,0.532355C0.961199,0.557158 0.966727,0.581801 0.971057,0.606145C0.977068,0.635389 0.965652,0.670637 0.943609,0.690821C0.925705,0.708104 0.906644,0.724921 0.886474,0.741129C0.878266,0.747574 0.870673,0.755590 0.864216,0.764455C0.857649,0.773469 0.852268,0.783329 0.848622,0.793283C0.839521,0.817328 0.829508,0.840513 0.818703,0.862753C0.806377,0.889945 0.776422,0.911752 0.746725,0.915124C0.722082,0.918583 0.696777,0.920985 0.670932,0.922241C0.660503,0.922631 0.649649,0.924653 0.639214,0.928029C0.628603,0.931462 0.618455,0.936276 0.609654,0.942185C0.588158,0.956289 0.566429,0.969161 0.544615,0.980803C0.518660,0.995556 0.481608,0.995591 0.455601,0.980864C0.433631,0.969177 0.411747,0.956246 0.390100,0.942072C0.381434,0.936257 0.371464,0.931513 0.361037,0.928111C0.350435,0.924651 0.339396,0.922581 0.328802,0.922189C0.303122,0.920964 0.277976,0.918606 0.253486,0.915202C0.223816,0.911881 0.193820,0.890131 0.181436,0.862930C0.170531,0.840561 0.160427,0.817237 0.151246,0.793046C0.147652,0.783248 0.142375,0.773550 0.135940,0.764669C0.129396,0.755638 0.121682,0.747474 0.113342,0.740930C0.093286,0.724844 0.074329,0.708157 0.056516,0.691008C0.034465,0.670882 0.022982,0.635655 0.028951,0.606369C0.033277,0.581863 0.038812,0.557055 0.045604,0.532087C0.048456,0.522048 0.049887,0.511099 0.049901,0.500132C0.049915,0.488980 0.048472,0.477841 0.045572,0.467645C0.038801,0.442843 0.033273,0.418199 0.028943,0.393856C0.022932,0.364612 0.034348,0.329363 0.056391,0.309179C0.074295,0.291896 0.093355,0.275079 0.113525,0.258871C0.121734,0.252426 0.129327,0.244410 0.135785,0.235545C0.142351,0.226531 0.147731,0.216672 0.151378,0.206718C0.160479,0.182673 0.170491,0.159487 0.181297,0.137247C0.193623,0.110055 0.223578,0.088248 0.253275,0.084876C0.277918,0.081417 0.303223,0.079015 0.329068,0.077759C0.339497,0.077369 0.350351,0.075347 0.360786,0.071971C0.371397,0.068539 0.381545,0.063724 0.390346,0.057815C0.411842,0.043711 0.433571,0.030839 0.455385,0.019198C0.481340,0.004444 0.518391,0.004409 0.544399,0.019136C0.566369,0.030823 0.588253,0.043754 0.609900,0.057928C0.618566,0.063743 0.628536,0.068487 0.638962,0.071889C0.649564,0.075349 0.660604,0.077419 0.671198,0.077811C0.696878,0.079036 0.722023,0.081394 0.746514,0.084798C0.776184,0.088119 0.806180,0.109869 0.818564,0.137070C0.829469,0.159439 0.839573,0.182763 0.848754,0.206954C0.852347,0.216752 0.857625,0.226451 0.864060,0.235332C0.870604,0.244362 0.878318,0.252526 0.886658,0.259070C0.906714,0.275155 0.925671,0.291843 0.943483,0.308992C0.965535,0.329118 0.977018,0.364345 0.971049,0.393631C0.966723,0.418137 0.961188,0.442945 0.954396,0.467913C0.951544,0.477952 0.950113,0.488901 0.950099,0.499868Z',
} as const;

function LoadingSVG({ control }: { control: 'indeterminate' | 'determinate' }) {
  return <svg width="38" height="38" viewBox="0 0 1 1" aria-hidden="true">
    <g transform={control === 'determinate' ? 'rotate(-72 .5 .5)' : 'rotate(90 .5 .5)'}>
      <path d={INITIAL_LOADING_PATHS[control]} />
    </g>
  </svg>;
}

export type LoadingProps = Omit<ComponentPropsWithRef<'div'>, 'children'> & {
  label?: string;
  contained?: boolean;
  scale?: number;
  value?: number;
};

export function Loading({ label = 'Loading', contained = false, scale, value, className = '', style, ...props }: LoadingProps) {
  const determinate = value !== undefined;
  const control = determinate ? 'determinate' : 'indeterminate';
  const clamped = determinate ? Math.max(0, Math.min(100, value)) : undefined;
  return <div
    {...props}
    className={`md-loading ${className}`.trim()}
    style={scale !== undefined ? { '--_loading-scale': scale, ...style } as CSSProperties : style}
    role="progressbar"
    aria-label={label}
    aria-valuemin={determinate ? 0 : undefined}
    aria-valuemax={determinate ? 100 : undefined}
    aria-valuenow={clamped}
    data-variant={contained ? 'contained' : 'uncontained'}
    data-control={control}
  >
    <LoadingSVG control={control} />
  </div>;
}

export type ProgressProps = Omit<ComponentPropsWithRef<'div'>, 'children'> & {
  label?: string;
  value?: number;
  variant?: 'linear' | 'circular';
  shape?: 'flat' | 'wave';
  size?: 'thin' | 'thick';
};

export function Progress({ label = 'Loading', value, variant = 'linear', shape = 'flat', size = 'thin', className = '', ...props }: ProgressProps) {
  const determinate = value !== undefined;
  const control = determinate ? 'determinate' : 'indeterminate';
  if (!determinate && variant === 'linear' && shape === 'flat' && size === 'thin') {
    return <div
      {...props}
      className={`md-progress-css ${className}`.trim()}
      role="progressbar"
      aria-label={label}
      data-variant="linear"
      data-control="indeterminate"
      data-shape="flat"
      data-size="thin"
    />;
  }
  const clamped = determinate ? Math.max(0, Math.min(100, value)) : undefined;
  return <div
    {...props}
    className={`md-progress ${className}`.trim()}
    role="progressbar"
    aria-label={label}
    aria-valuemin={determinate ? 0 : undefined}
    aria-valuemax={determinate ? 100 : undefined}
    aria-valuenow={clamped}
    data-variant={variant}
    data-control={control}
    data-shape={shape}
    data-size={size}
  >
    <svg width="48" height={variant === 'circular' ? 48 : 4} aria-hidden="true">
      <path className="md-progress-track" />
      <path className="md-progress-active" />
      <path className="md-progress-active md-progress-second" />
      <rect className="md-progress-stop" />
    </svg>
  </div>;
}

export type CardProps = Omit<ComponentPropsWithoutRef<'div'>, 'title'> & {
  variant?: 'filled' | 'outlined' | 'elevated';
  headline?: ReactNode;
  headlineAs?: 'h2' | 'h3' | 'h4';
  supporting?: ReactNode;
  actions?: ReactNode;
  as?: 'article' | 'section' | 'div';
};

export function Card({
  variant = 'outlined', headline, headlineAs: Heading = 'h2', supporting, actions,
  as = 'article', className = '', children, ...props
}: CardProps) {
  const hasHeader = headline != null || supporting != null;
  const body = hasHeader || actions != null ? <>
    <div className="md-card-content">
      {headline != null && <Heading className="md-card-headline">{headline}</Heading>}
      {supporting != null && <p className="md-card-supporting-text">{supporting}</p>}
      {children}
    </div>
    {actions != null && <div className="md-card-actions">{actions}</div>}
  </> : children;
  const classes = `md-card md-${variant}-card ${className}`.trim();
  if (as === 'section') return <section {...props} className={classes}>{body}</section>;
  if (as === 'div') return <div {...props} className={classes}>{body}</div>;
  return <article {...props} className={classes}>{body}</article>;
}

export type AppBarProps = Omit<ComponentPropsWithRef<'header'>, 'title'> & {
  title: ReactNode;
  subtitle?: ReactNode;
  titleAs?: 'h1' | 'h2';
  variant?: 'small' | 'centered' | 'medium-flexible' | 'large-flexible';
  leading?: ReactNode;
  actions?: ReactNode;
};

export function AppBar({
  title, subtitle, titleAs: TitleTag = 'h1', variant = 'small', leading, actions,
  className = '', children, ...props
}: AppBarProps) {
  const expanded = variant === 'medium-flexible' || variant === 'large-flexible';
  const copy = <div className={`md-appbar-copy ${expanded ? 'md-appbar-expanded' : ''}`.trim()}>
    <TitleTag className="md-appbar-title">{title}</TitleTag>
    {subtitle != null && subtitle !== '' && <p className="md-appbar-subtitle">{subtitle}</p>}
  </div>;
  return <header
    {...props}
    className={`md-app-bar ${className}`.trim()}
    aria-label={props['aria-label'] ?? (typeof title === 'string' ? title : undefined)}
    data-variant={variant}
    data-orientation="horizontal"
    data-size={expanded ? variant.replace('-flexible', '') : 'small'}
    data-modern=""
    data-control={subtitle != null && subtitle !== '' ? 'subtitle' : 'title'}
  >
    <div className="md-appbar-row">
      {leading}
      {!expanded && copy}
      <div className="md-appbar-actions">
        {actions}
        {children}
      </div>
    </div>
    {expanded && copy}
  </header>;
}

export type ButtonProps = NativeButton & ButtonAppearance & {
  variant?: 'filled' | 'tonal' | 'outlined' | 'text' | 'elevated';
  color?: 'primary' | 'secondary' | 'tertiary' | 'error';
  resize?: 'fixed' | 'flexible';
  loading?: boolean;
};

export function Button({
  variant = 'filled', size = 'small', shape = 'round', type = 'button',
  color, resize, pressed, loading, disabled, children, className = '', ...props
}: ButtonProps) {
  if (loading === undefined) {
    return <button {...props} type={type} disabled={disabled} className={`md-button md-${variant}-button ${className}`.trim()}
      data-size={size} data-shape={shape} data-color={color} data-group-resize={resize} aria-pressed={pressed ?? props['aria-pressed']}>{children}</button>;
  }
  return <span className="md-loading-button-slot">
    <button {...props} type={type} disabled={loading || disabled} aria-busy={loading ? 'true' : undefined}
      className={`md-button md-${variant}-button md-loading-button ${className}`.trim()}
      data-size={size} data-shape={shape} data-color={color} data-group-resize={resize} aria-pressed={pressed ?? props['aria-pressed']}>
      <span data-button-label>{children}</span>
      <span className="md-loading md-button-loading-disk" data-variant="uncontained" data-control="determinate" aria-hidden="true">
        <LoadingSVG control="indeterminate" />
      </span>
    </button>
  </span>;
}

export type ButtonLinkProps = Omit<ComponentPropsWithRef<'a'>, 'color'> &
  Pick<ButtonProps, 'variant' | 'color' | 'size' | 'shape'> & { href: string };

export function ButtonLink({
  variant = 'filled', size = 'small', shape = 'round', color, className = '', ...props
}: ButtonLinkProps) {
  return <a {...props} className={`md-button md-${variant}-button ${className}`.trim()}
    data-size={size} data-shape={shape} data-color={color} />;
}

export type IconButtonProps = Omit<NativeButton, 'aria-label'> & ButtonAppearance & {
  label: string;
  variant?: 'standard' | 'filled' | 'tonal' | 'outlined';
  width?: 'narrow' | 'default' | 'wide';
  loading?: boolean;
  children: ReactNode;
};

export function IconButton({
  variant = 'standard', size = 'small', shape = 'round', width = 'default',
  type = 'button', label, pressed, loading, disabled, children, className = '', ...props
}: IconButtonProps) {
  if (loading === undefined) {
    return <button {...props} type={type} disabled={disabled} className={`md-icon-button md-${variant}-icon-button ${className}`.trim()}
      data-size={size} data-shape={shape} data-width={width} aria-label={label}
      aria-pressed={pressed ?? props['aria-pressed']}>{children}</button>;
  }
  return <span className="md-loading-button-slot">
    <button {...props} type={type} disabled={loading || disabled} aria-busy={loading ? 'true' : undefined}
      className={`md-icon-button md-${variant}-icon-button md-loading-button ${className}`.trim()}
      data-size={size} data-shape={shape} data-width={width} aria-label={label}
      aria-pressed={pressed ?? props['aria-pressed']}>
      <span data-button-label>{children}</span>
      <span className="md-loading md-button-loading-disk" data-variant="uncontained" data-control="determinate" aria-hidden="true">
        <LoadingSVG control="indeterminate" />
      </span>
    </button>
  </span>;
}

export type ListProps = ComponentPropsWithRef<'ul'>;

export function List({ className = '', ...props }: ListProps) {
  return <ul data-variant="standard" data-shape="expressive" data-size="one-line"
    data-width="icon" data-divider="none" {...props} className={`md-list ${className}`.trim()} />;
}

export function SearchBar({ label, leading, action, placeholder = label, className = '', ...props }: ComponentPropsWithRef<'input'> & {
  label: string; leading?: ReactNode; action?: ReactNode;
}) {
  return <div className={`md-search-bar ${className}`.trim()} data-control="contained" data-leading={leading ? 'icon' : 'none'}
    onClick={event => {
      if ((event.target as Element).closest('button,input')) return;
      event.currentTarget.querySelector<HTMLInputElement>('.md-search-input')?.focus({ preventScroll: true });
    }}>
    {leading && <span className="md-search-leading-slot"><span className="md-search-leading" aria-hidden="true">{leading}</span></span>}
    <input {...props} type="search" className="md-search-input" aria-label={label} placeholder={placeholder} />
    {action != null && <div className="md-search-actions"><span className="md-search-action-target">{action}</span></div>}
  </div>;
}

export function SplitButton({ label, size = 'small', variant = 'tonal', primary, menu, className = '' }: {
  label: string; size?: ButtonProps['size']; variant?: ButtonProps['variant']; primary: ReactNode; menu: ReactNode; className?: string;
}) {
  return <div role="group" aria-label={label} className={`md-split-button ${className}`.trim()}
    data-variant={variant} data-size={size} data-shape="icon-label">{primary}{menu}</div>;
}

export type ButtonGroupVariant = 'filled' | 'tonal' | 'outlined' | 'elevated';

export type ButtonGroupProps = ComponentPropsWithRef<'div'> & {
  label: string;
  size?: Size;
  width?: 'hug' | 'fill';
  selection?: 'none' | 'single' | 'single-optional' | 'multiple';
  controlled?: boolean;
};

export function ButtonGroup({
  label, size = 'small', width = 'hug', selection = 'none', controlled, className = '', children, ...props
}: ButtonGroupProps) {
  return <div {...props} role="group" aria-label={label} className={`md-button-group ${className}`.trim()}
    data-control="standard" data-size={size} data-width={width}
    data-shape={selection === 'single-optional' ? 'single' : selection}
    data-selection={selection === 'single-optional' ? 'optional' : undefined}
    data-controlled={controlled ? '' : undefined}>{children}</div>;
}

export type ConnectedButtonGroupOption = {
  value: string;
  label?: string;
  icon?: ReactNode;
  ariaLabel?: string;
  resize?: 'fixed' | 'flexible';
  disabled?: boolean;
};

type ConnectedButtonGroupCommon = {
  label: string;
  variant?: ButtonGroupVariant;
  size?: Size;
  width?: 'hug' | 'fill';
  outerShape?: Shape;
  options: readonly ConnectedButtonGroupOption[];
  disabled?: boolean;
  className?: string;
  style?: ComponentPropsWithRef<'div'>['style'];
};

export type ConnectedButtonGroupProps = ConnectedButtonGroupCommon & (
  | { selection?: 'single'; value: string; onChange: (value: string) => void }
  | { selection: 'single-optional'; value: string | null; onChange: (value: string | null) => void }
  | { selection: 'multiple'; value: readonly string[]; onChange: (value: string[]) => void }
);

export function ConnectedButtonGroup(props: ConnectedButtonGroupProps) {
  const {
    label, variant = 'filled', size = 'small', width = 'fill', outerShape = 'round',
    options, disabled, className = '', style,
  } = props;
  const isSelected = (optionValue: string) => props.selection === 'multiple'
    ? props.value.includes(optionValue)
    : props.value === optionValue;
  const firstEnabled = options.findIndex(option => !(disabled || option.disabled));
  const initialFocusIndex = firstEnabled >= 0 ? firstEnabled : 0;
  return <div role="group" aria-label={label} className={`md-button-group ${className}`.trim()} style={style}
    data-control="connected" data-width={width} data-variant={variant} data-size={size}
    data-shape={props.selection === 'multiple' ? 'multiple' : 'single'}
    data-selection={props.selection === 'single-optional' ? 'optional' : undefined}
    data-outer-shape={outerShape === 'square' ? 'square' : undefined}
    data-controlled="">
    {options.map((option, index) => {
      const selected = isSelected(option.value);
      const hasLabel = option.label != null && option.label !== '';
      const iconOnly = option.icon != null && !hasLabel;
      return <Button key={option.value} variant={variant} size={size} resize={option.resize} disabled={disabled || option.disabled}
        pressed={selected} data-group-button={index} data-icon-only={iconOnly ? '' : undefined}
        aria-label={iconOnly ? (option.ariaLabel ?? option.value) : option.ariaLabel}
        tabIndex={index === initialFocusIndex ? 0 : -1}
        onClick={() => {
          if (props.selection === 'multiple') {
            const next = selected ? props.value.filter(item => item !== option.value) : [...props.value, option.value];
            props.onChange(next);
          } else if (props.selection === 'single-optional') {
            props.onChange(selected ? null : option.value);
          } else if (!selected) {
            props.onChange(option.value);
          }
        }}>
        {option.icon != null ? <>
          {option.icon}
          {hasLabel && <span>{option.label}</span>}
        </> : <>
          <span className="md-group-check" aria-hidden="true">
            <svg viewBox="0 -960 960 960" fill="currentColor"><path d="M382-240 154-468l57-57 171 171 367-367 57 57-424 424Z" /></svg>
          </span>
          <span>{option.label}</span>
        </>}
      </Button>;
    })}
  </div>;
}

export function Fab({ label, size = 'default', variant = 'primary-container', className = '', ...props }: NativeButton & {
  label: string; size?: 'small' | 'default' | 'medium' | 'large'; variant?: 'primary-container' | 'secondary-container' | 'tertiary-container';
}) {
  return <button {...props} type="button" aria-label={label} className={`md-button md-fab ${className}`.trim()}
    data-size={size} data-variant={variant} data-width="default" />;
}

export function NavigationRail({ label, children, action, footer, width = 'narrow', className = '' }: {
  label: string; children: ReactNode; action?: ReactNode; footer?: ReactNode; width?: 'default' | 'narrow'; className?: string;
}) {
  return <nav aria-label={label} className={`md-navigation md-navigation-rail ${className}`.trim()}
    data-variant="collapsed" data-width={width} data-orientation="vertical" data-alignment="top"
    data-layout="standard" data-indicator="fill" data-size="default">
    {action != null && <header>{action}</header>}
    <div className="md-nav-items">{children}</div>
    {footer != null && <footer>{footer}</footer>}
  </nav>;
}

export function NavigationBar({ label, children, variant = 'vertical', className = '', ...props }: ComponentPropsWithRef<'nav'> & {
  label: string; variant?: 'vertical' | 'horizontal' | 'adaptive';
}) {
  return <nav {...props} aria-label={label} className={`md-navigation md-navigation-bar ${className}`.trim()}
    data-variant={variant} data-orientation={variant} data-alignment="center" data-navigation-group=""
    data-layout="standard" data-indicator="fill" data-size="default">
    <div className="md-nav-items">{children}</div>
  </nav>;
}

export type NavigationItemBadge = {
  badge?: 'small' | 'labeled';
  badgeText?: string | number;
};

export function NavigationRailItem({ label, icon, badge, badgeText, className = '', ...props }: NativeButton & NavigationItemBadge & {
  label: string; icon: ReactNode;
}) {
  return <button {...props} type="button" className={`md-nav-item ${className}`.trim()} data-navigation-item="">
    <span className="md-nav-indicator">
      <span className="md-nav-icon" aria-hidden="true">
        {icon}
        {badge && <Badge variant={badge} content={badgeText} className="md-nav-badge" />}
      </span>
      <span className="md-nav-label" data-navigation-label={label}><span>{label}</span></span>
    </span>
  </button>;
}

// NavigationRegion uses the same item anatomy for bars and rails.
export const NavigationItem = NavigationRailItem;

export function SideSheet({ title, headerAction, footer, children, variant = 'docked', className = '', ...props }: ComponentPropsWithRef<'aside'> & {
  title: string; headerAction?: ReactNode; footer?: ReactNode; variant?: 'docked' | 'detached';
}) {
  return <aside {...props} aria-label={title} className={`md-sheet md-side-sheet ${className}`.trim()}
    data-control="standard" data-variant={variant} data-orientation="end">
    <header className="md-sheet-header"><h2 className="md-sheet-title">{title}</h2>{headerAction}</header>
    <div className="md-sheet-body">{children}</div>
    {footer && <footer className="md-sheet-footer">{footer}</footer>}
  </aside>;
}

export type ListItemButtonProps = NativeButton & { leading?: ReactNode; supporting?: ReactNode; trailing?: ReactNode; actions?: ReactNode };

export function ListItemButton({ leading, supporting, trailing, actions, children, className = '', type = 'button', ...props }: ListItemButtonProps) {
  const content = <>
    {leading != null && <span className="md-list-leading md-list-icon" aria-hidden="true">{leading}</span>}
    <span className="md-list-body"><span className="md-list-label">{children}</span>{supporting != null && <span className="md-list-supporting">{supporting}</span>}</span>
    {trailing != null && <span className="md-list-tail">{trailing}</span>}
  </>;
  const button = <button {...props} type={type} className={`md-list-item ${className}`.trim()} data-list-item="">
    {actions == null ? content : <span className="md-list-main">{content}</span>}
  </button>;
  return actions == null ? button : <div className="md-list-row">
    {button}
    <div className="md-list-actions">{actions}</div>
  </div>;
}

export type CheckboxProps = Omit<ComponentPropsWithRef<'input'>, 'type' | 'children'> & {
  labelRef?: ComponentPropsWithRef<'label'>['ref'];
};

export function Checkbox({ labelRef, ...props }: CheckboxProps) {
  return <label ref={labelRef} className="md-checkbox">
    <input {...props} type="checkbox" />
    <span className="md-checkbox-box" aria-hidden="true">
      <svg className="md-checkbox-check" viewBox="0 0 18 18" fill="none">
        <path d="m4 9 3 3 7-7" stroke="currentColor" strokeWidth="2" />
      </svg>
      <svg className="md-checkbox-dash" viewBox="0 0 18 18" fill="none">
        <path d="M4 9h10" stroke="currentColor" strokeWidth="2" />
      </svg>
    </span>
  </label>;
}

type FieldOptions = {
  label?: string;
  variant?: 'outlined' | 'filled';
  fieldStyle?: 'expressive' | 'baseline';
  clearable?: boolean;
  invalid?: boolean;
  supporting?: ReactNode;
  leading?: ReactNode;
  trailing?: ReactNode;
  containerClassName?: string;
};

type FieldControl = Pick<ComponentPropsWithRef<'input'>, 'id' | 'placeholder' | 'aria-invalid' | 'aria-describedby' | 'disabled' | 'readOnly'>;

function Field({
  label, variant = 'outlined', fieldStyle, clearable, invalid, supporting, leading, trailing, containerClassName = '',
  control, children,
}: FieldOptions & { control: FieldControl; children: (props: FieldControl) => ReactNode }) {
  const generatedId = useId();
  const id = control.id ?? generatedId;
  const invalidState = invalid ?? control['aria-invalid'] ?? false;
  const description = [control['aria-describedby'], supporting != null ? `${id}-help` : null].filter(Boolean).join(' ');
  return <div
    className={`md-${variant}-text-field ${containerClassName}`.trim()}
    data-control={fieldStyle === 'baseline' ? 'baseline' : undefined}
    data-invalid={invalidState}
  >
    {variant === 'outlined' && fieldStyle === 'baseline' && <>
      <fieldset className="md-field-outline" aria-hidden="true"><legend>{label}</legend></fieldset>
      <fieldset className="md-field-outline md-field-focus-outline" aria-hidden="true"><legend>{label}</legend></fieldset>
    </>}
    {label && <label htmlFor={id} data-slot="label">{label}</label>}
    {leading != null && <span data-slot="leading-icon" aria-hidden="true">{leading}</span>}
    {children({ id, placeholder: control.placeholder ?? ' ', 'aria-invalid': invalidState, 'aria-describedby': description || undefined })}
    {trailing != null ? <span data-slot="trailing-icon">{trailing}</span> : clearable && !control.readOnly && <button
      type="button"
      className="md-field-clear"
      data-field-clear=""
      aria-label="Clear"
      tabIndex={-1}
      disabled={control.disabled}
    >
      <span data-slot="trailing-icon" aria-hidden="true">
        <svg viewBox="0 -960 960 960" width="24" height="24" fill="currentColor"><path d="m336-280 144-144 144 144 56-56-144-144 144-144-56-56-144 144-144-144-56 56 144 144-144 144 56 56ZM480-80q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Zm0-80q134 0 227-93t93-227q0-134-93-227t-227-93q-134 0-227 93t-93 227q0 134 93 227t227 93Zm0-320Z" /></svg>
      </span>
    </button>}
    {supporting != null && <small data-slot="supporting-text" id={`${id}-help`}>{supporting}</small>}
  </div>;
}

export type TextFieldProps = ComponentPropsWithRef<'input'> & FieldOptions & { label: string };

export function TextField({
  label, variant, fieldStyle, clearable, invalid, supporting, leading, trailing, containerClassName, ...props
}: TextFieldProps) {
  return <Field {...{ label, variant, fieldStyle, clearable, invalid, supporting, leading, trailing, containerClassName }} control={props}>
    {control => <input {...props} {...control} />}
  </Field>;
}

export type TextAreaProps = ComponentPropsWithRef<'textarea'> & FieldOptions;

export function TextArea({
  label, variant, fieldStyle, clearable, invalid, supporting, leading, trailing, containerClassName,
  rows = 2, style, ...props
}: TextAreaProps) {
  const sizingStyle = { ...style, '--_field-rows': rows };
  return <Field {...{ label, variant, fieldStyle, clearable, invalid, supporting, leading, trailing, containerClassName }} control={props}>
    {control => <textarea {...props} {...control} rows={rows} style={sizingStyle} />}
  </Field>;
}

export function ConnectedFields({ className = '', ...props }: ComponentPropsWithRef<'div'>) {
  return <div {...props} className={`md-connected-fields ${className}`.trim()} />;
}

interface SnackbarController {
  show(panel: HTMLElement, opener?: Element | null, duration?: number): void;
  dismiss(panel: HTMLElement): void;
}
function isSnackbarController(value: unknown): value is SnackbarController {
  return typeof value === 'object' && value !== null && 'show' in value && typeof value.show === 'function' && 'dismiss' in value && typeof value.dismiss === 'function';
}
export type SnackbarProps = Omit<ComponentPropsWithRef<'div'>, 'ref' | 'children'> & {
  open: boolean; onOpenChange: (open: boolean) => void; message: string;
  action?: ReactNode; duration?: number;
};
export function Snackbar({ open, onOpenChange, message, action, duration = 0, className = '', ...props }: SnackbarProps) {
  const ref = useRef<HTMLDivElement>(null);
  const changed = useRef(onOpenChange);
  useLayoutEffect(() => { changed.current = onOpenChange; }, [onOpenChange]);
  useLayoutEffect(() => {
    const panel = ref.current;
    const controller: unknown = Reflect.get(globalThis, 'MaterialSnackbars');
    if (!panel || !isSnackbarController(controller)) return undefined;
    const toggled = (event: ToggleEvent) => { if (event.newState === 'closed') changed.current(false); };
    panel.addEventListener('toggle', toggled);
    if (open) controller.show(panel, document.activeElement, duration);
    else if (panel.matches(':popover-open')) controller.dismiss(panel);
    return () => {
      panel.removeEventListener('toggle', toggled);
      if (panel.matches(':popover-open')) controller.dismiss(panel);
    };
  }, [open, duration, message]);
  return <div {...props} ref={ref} popover="manual" role="status" aria-live="polite" data-component-assets="" data-variant="two-lines"
    className={`md-snackbar ${className}`.trim()}>
    <span className="md-feedback-text">{message}</span>{action}
    <IconButton label="Dismiss notification" className="md-snackbar-close" data-snackbar-close="">
      <svg viewBox="0 0 24 24" width="24" height="24" fill="currentColor" aria-hidden="true"><path d="m18.3 5.7-1.4-1.4L12 9.2 7.1 4.3 5.7 5.7l4.9 4.9-4.9 4.9 1.4 1.4 4.9-4.9 4.9 4.9 1.4-1.4-4.9-4.9z" /></svg>
    </IconButton>
  </div>;
}

type DialogController = {
  open(panel: HTMLDialogElement, opener?: HTMLElement): Promise<void>;
  close(panel: HTMLDialogElement, result: string, reason: string): Promise<void>;
  dispose(panel: HTMLDialogElement): void;
};

function isDialogController(value: unknown): value is DialogController {
  return typeof value === 'object' && value !== null && 'open' in value && typeof value.open === 'function'
    && 'close' in value && typeof value.close === 'function' && 'dispose' in value && typeof value.dispose === 'function';
}

export type DialogProps = Omit<ComponentPropsWithRef<'dialog'>, 'ref' | 'onClose' | 'onCancel' | 'title'> & {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onAfterClose?: () => void;
  opener?: HTMLElement | null;
  title: ReactNode;
  headerAction?: ReactNode;
  description?: ReactNode;
  actions?: ReactNode;
};

export function Dialog({
  open, onOpenChange, onAfterClose, opener, title, headerAction, description, actions, children,
  className = '', ...props
}: DialogProps) {
  const id = useId();
  const ref = useRef<HTMLDialogElement>(null);

  useLayoutEffect(() => {
    const panel = ref.current;
    if (!panel) return undefined;
    return () => {
      const controller: unknown = Reflect.get(globalThis, 'MaterialDialogs');
      if (isDialogController(controller)) controller.dispose(panel);
    };
  }, []);

  useLayoutEffect(() => {
    const panel = ref.current;
    if (!panel) return undefined;
    // Forge detects dismissal. The React owner accepts it by changing open.
    function requestClose(event: Event) {
      if (event.target !== panel) return;
      const { reason } = (event as CustomEvent<{ reason: string }>).detail;
      if (reason === 'controlled') return;
      event.preventDefault();
      onOpenChange(false);
    }
    function afterClose(event: Event) {
      if (event.target !== panel) return;
      if (open) onOpenChange(false);
      onAfterClose?.();
    }
    panel.addEventListener('md-dialog-beforeclose', requestClose);
    panel.addEventListener('md-dialog-closed', afterClose);
    return () => {
      panel.removeEventListener('md-dialog-beforeclose', requestClose);
      panel.removeEventListener('md-dialog-closed', afterClose);
    };
  }, [open, onOpenChange, onAfterClose]);

  useLayoutEffect(() => {
    const panel = ref.current;
    const controller: unknown = Reflect.get(globalThis, 'MaterialDialogs');
    if (!panel || !isDialogController(controller)) return;
    if (open) void controller.open(panel, opener ?? undefined);
    else void controller.close(panel, '', 'controlled');
  }, [open, opener]);

  return <dialog {...props} ref={ref} className={`md-dialog ${className}`.trim()} data-dialog-surface="" data-variant="basic"
    aria-labelledby={`${id}-heading`} aria-describedby={description != null ? `${id}-support` : undefined}>
    <header className="md-basic-header"><h2 id={`${id}-heading`}>{title}</h2>{headerAction}</header>
    <div className="md-dialog-content" data-dialog-content="">
      {description != null && <p data-slot="supporting-text" id={`${id}-support`}>{description}</p>}
      {children}
    </div>
    {actions != null && <footer className="md-basic-actions">{actions}</footer>}
  </dialog>;
}

export function NativeSelect({ className, ...props }: ComponentPropsWithRef<'select'>) {
  return <div className="md-outlined-select">
    <select className={className} {...props} />
    <span data-slot="trailing-icon" aria-hidden="true"><Chevron /></span>
  </div>;
}

function Chevron() {
  return <svg viewBox="0 0 24 24" width="24" height="24" fill="currentColor" aria-hidden="true">
    <path d="m7.4 8.6 4.6 4.6 4.6-4.6L18 10l-6 6-6-6z" />
  </svg>;
}

export { ChipSelect, Select, SelectOption } from './select.js';
export type { SelectProps } from './select.js';

export type FilterChipProps = NativeButton & {
  selected?: boolean;
  elevated?: boolean;
  chipStyle?: 'expressive' | 'baseline';
  leading?: ReactNode;
};

export function FilterChip({
  selected = false, elevated = false, chipStyle, leading, type = 'button',
  className = '', children, ...props
}: FilterChipProps) {
  return <button
    {...props}
    type={type}
    className={`md-filter-chip ${className}`.trim()}
    data-family="chip"
    data-variant="filter"
    data-control={chipStyle === 'baseline' ? 'baseline' : undefined}
    data-selected={String(selected)}
    data-elevated={String(elevated)}
    data-shape={leading != null ? 'icon' : 'label'}
    aria-pressed={selected}
  >
    <span className="md-chip-icon md-chip-check" data-slot="leading-icon" aria-hidden="true">
      <svg viewBox="0 0 24 24" width="24" height="24" fill="currentColor"><path d="m9 16.17-4.17-4.17-1.42 1.41L9 19 21 7l-1.41-1.41z" /></svg>
    </span>
    {leading != null && <span className="md-chip-icon md-chip-leading" data-slot="leading-icon" aria-hidden="true">{leading}</span>}
    <span className="md-chip-label">{children}</span>
  </button>;
}

export function Disclosure({ label, summary, children, compact, className = '', ...props }: ComponentPropsWithRef<'details'> & {
  label: string; summary?: ReactNode; compact?: boolean;
}) {
  return <details {...props} data-density={compact ? 'compact' : undefined} className={`tokens-export-disclosure md-react-disclosure ${className}`.trim()}>
    <summary>
      <span className="tokens-export-disclosure-label">
        <span className="md-disclosure-title">{label}</span>
        {summary != null && <span className="md-disclosure-supporting">{summary}</span>}
      </span>
      <span className="tokens-export-chevron" aria-hidden="true">
        <Chevron />
      </span>
    </summary>
    <div>{children}</div>
  </details>;
}

export { CommandMenu, RowCommandMenu } from './menu.js';
export type { Menu, RowMenuHandle } from './menu.js';
export { AnchoredDialog } from './anchored-dialog.js';

export { Tabs, TabPanel } from './tabs.js';
export type { TabsProps } from './tabs.js';
