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
    /** Empty without a category; `hue` is then null. */
    category: string;
    /** Hue slot 0–6, mapped to --w-hue-N. */
    hue: number | null;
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
    /** Hue slot 0–6, mapped to --w-hue-N; null for "Uncategorized". */
    hue: number | null;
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

/** What a Statement row needs: a Recap entry, or a Home entry without the balance. */
export type StatementEntry = Omit<Entry, 'balance' | 'balanceLabel'> & {
    balance?: number;
    balanceLabel?: string;
    /** "Today", "Yesterday", "Thu, 5 Nov 2026": heads the day when rows are grouped by day. */
    dayLabel?: string;
};

/** Home's month totals: the same fields as the Recap's closing line. */
export type MonthTotals = Closing;

export type HomeEntry = Omit<Entry, 'balance' | 'balanceLabel'> & {
    dayLabel: string;
};

export type HomeProps = SharedProps & {
    month: string;
    monthLabel: string;
    prev: string;
    next: string;
    summary: MonthTotals;
    entries: HomeEntry[];
};

/** One receipt row of the slip; every field is text, as it is posted. */
export type TxItem = {
    nama: string;
    qty: string;
    unit_price: string;
    line_total: string;
};

/** The slip's fields under the names the handlers bind. */
export type TxValues = {
    arah: Direction;
    tanggal: string;
    amount: string;
    kategori: string;
    kategori_baru: string;
    title: string;
    pihak: string;
    dompet: string;
    catatan: string;
    photo: string;
    source: string;
    items: TxItem[];
};

export type SlipCategory = { id: string; name: string; arah: Direction };

export type SlipProps = {
    action: string;
    values: TxValues;
    categories: SlipCategory[];
    wallets: string[];
    /** The stored receipt photo the slip links to. */
    photoId?: string;
    submitLabel: string;
};

export type CreateProps = SharedProps & SlipProps;

export type EditProps = SharedProps & SlipProps & { id: string };

/** What a scan read, flashed to the Scan page: the slip's values plus the photo and the AI's warnings. */
export type ScanDraft = TxValues & {
    photoId: string;
    warnings: string[];
};

export type ScanProps = SharedProps & {
    categories: SlipCategory[];
    wallets: string[];
};
