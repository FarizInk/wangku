// Prop shapes the Go handlers send. Money labels are formatted on the
// server (backend/rupiah); the client never formats Rupiah.

export type AuthUser = {
    id: string;
    username: string;
    name: string;
    is_admin: boolean;
};

export type SharedProps = {
    auth: { user: AuthUser | null };
    appName: string;
};

export type Direction = 'out' | 'in';

export type Entry = {
    id: string;
    date: string;
    dateLabel: string;
    title: string;
    party: string;
    wallet: string;
    direction: Direction;
    amount: number;
    amountLabel: string;
    balance: number;
    balanceLabel: string;
};

export type Closing = {
    out: number;
    in: number;
    net: number;
    outLabel: string;
    inLabel: string;
    netLabel: string;
};

export type Category = {
    name: string;
    total: number;
    totalLabel: string;
    /** 0–1 of the largest category; 0 when every total is 0. */
    share: number;
    /** Hue slot 0–6, mapped to --w-hue-N. */
    hue: number;
};

export type TrendBar = {
    month: string;
    label: string;
    amountLabel: string;
    height: number;
    selected: boolean;
};

export type RecapProps = SharedProps & {
    month: string;
    monthLabel: string;
    prev: string;
    next: string;
    entries: Entry[];
    closing: Closing;
    categoriesOut: Category[];
    categoriesIn: Category[];
    trend: TrendBar[];
};
