export interface Activity {
    scanning: string[];
    waiting: number;
    ready: number;
    failed: number;
}

export type Role = 'admin' | 'member';

export interface User {
    id: number;
    name: string;
    email: string;
    role: Role;
    created_at: string;
}

export type LibraryKind = 'general' | 'homemade';

export type FolderRule = 'none' | 'creator' | 'creator_shoot';

export interface APIToken {
    id: number;
    name: string;
    last_used_at: string | null;
    created_at: string;
}

export interface Bookmark {
    id: number;
    user_id: number;
    url: string;
    site: string;
    title: string;
    notes: string | null;
    embed_url: string | null;
    private: boolean;
    created_at: string;
    tags?: Tag[];
    creators?: Creator[];
    user?: { id: number; name: string };
}

export interface RedgifsFollow {
    id: number;
    kind: 'creator' | 'tag' | 'niche';
    name: string;
    auto_save: boolean;
    checked_at: string | null;
}

export interface DiscoveredGif {
    id: string;
    user_name: string;
    description: string;
    tags: string[];
    width: number;
    height: number;
    duration_ms: number;
    has_audio: boolean;
    image: string;
}

export interface DiscoverShelf<T> {
    items: T[];
    failed: boolean;
}

export interface RedgifsPost {
    id: number;
    redgifs_id: string;
    user_name: string;
    description: string | null;
    tags: string[];
    width: number;
    height: number;
    duration_ms: number | null;
    has_audio: boolean;
    posted_at: string;
    media_item_id: number | null;
}

export interface Library {
    id: number;
    name: string;
    path: string;
    kind: LibraryKind;
    folder_rule: FolderRule;
    scanned_at: string | null;
    scan_started_at: string | null;
    created_at: string;
    items_count?: number;
    parent_id: number | null;
    folders?: Library[];
}

export interface Tag {
    id: number;
    name: string;
}

export interface Creator {
    id: number;
    name: string;
    disambiguation: string | null;
}

export interface Studio {
    id: number;
    name: string;
}

export interface FolderEntry {
    name: string;
    path: string;
    library: string | null;
}

export interface FolderLocation {
    path: string;
    parent: string | null;
    library: string | null;
    folders: FolderEntry[];
}

export type MediaKind = 'photo' | 'video';

export interface MediaItem {
    id: number;
    library_id: number;
    path: string;
    kind: MediaKind;
    size: number;
    modified_at: string;
    width: number | null;
    height: number | null;
    duration_ms: number | null;
    title: string | null;
    details: string | null;
    date: string | null;
    rating: number | null;
    source_url: string | null;
    explicitness: Explicitness | null;
    explicitness_manual: boolean;
    stash_id: string | null;
    processed_at: string | null;
    missing_at: string | null;
    created_at: string;
    library?: Library;
    studio?: Studio | null;
    tags?: Tag[];
    creators?: Creator[];
}

export type Explicitness = 'clothed' | 'suggestive' | 'nude' | 'explicit';
export type Heat = '' | 'covered' | 'bare' | Explicitness;

export type MediaSort = '' | 'oldest' | 'taken' | 'rating' | 'longest' | 'largest' | 'random';

export interface MediaFilters {
    show: '' | 'photos' | 'videos';
    sort: MediaSort;
    seed: string;
    q: string;
    rating: number;
    shape: '' | 'vertical' | 'horizontal' | 'square';
    length?: '' | 'short' | 'long';
    library: number;
    folder: string;
    tag: number;
    creator: number;
    studio: number;
    list: number;
    liked: boolean;
    collection: number;
    heat: Heat;
}

export interface CollectionCard {
    id: number;
    name: string;
    owner_id: number;
    owner_name: string;
    smart: boolean;
    shared: number;
    items: number;
    cover_id: number | null;
}

export type SharePermission = 'view' | 'contribute' | 'manage';

export interface Collection {
    id: number;
    user_id: number;
    name: string;
    description: string | null;
    cover_id: number | null;
    smart_filters: string | null;
    owner?: User;
    shares?: { id: number; user_id: number; permission: SharePermission }[];
}

export interface ListCard {
    id: number;
    name: string;
    items: number;
    cover_id: number | null;
}

export interface ListChoice {
    id: number;
    name: string;
    has: boolean;
}

export type CatalogueKind = 'creators' | 'studios' | 'tags';

export interface CatalogueEntry {
    id: number;
    name: string;
    items: number;
    cover_id: number;
}

export interface CreatorDetails extends Creator {
    details: string | null;
    aliases?: { id: number; alias: string }[];
    links?: { id: number; url: string }[];
}

export interface CursorPage<T> {
    data: T[];
    next_page_url: string | null;
    prev_page_url: string | null;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            status: string | null;
            activity: Activity | null;
            auth: {
                user: User | null;
                permissions: { users: { manage: boolean }; libraries: { manage: boolean } };
            };
        };
        flashDataType: {
            status?: string;
            trashed?: number[];
            token?: string;
        };
    }
}

export interface ShelfCard {
    name: string;
    library: number;
    folder: string;
    files: number;
    cover: number | null;
}

export interface DiaryEntry {
    id: number;
    user_id: number;
    happened_on: string;
    title: string | null;
    body: string;
    mood: string | null;
    private: boolean;
    user?: { id: number; name: string };
    media?: MediaItem[];
    toys?: Toy[];
}

export interface Toy {
    id: number;
    user_id: number;
    name: string;
    kind: string;
    brand: string | null;
    material: string | null;
    care_notes: string;
    url: string | null;
    wishlist: boolean;
    private: boolean;
    last_used_on: string | null;
    photo_path: string | null;
    price_cents: number | null;
    previous_price_cents: number | null;
    currency: string | null;
    price_dropped_at: string | null;
    updated_at: string;
    user?: { id: number; name: string };
}

export interface Wish {
    id: number;
    category: string;
    text: string;
}

export interface DateNight {
    id: number;
    user_id: number;
    planned_on: string;
    title: string;
    plan: string;
    outfit: string | null;
    private: boolean;
    user?: { id: number; name: string };
    toys?: Toy[];
    wishes?: Wish[];
}

export interface SelfCheckStatus {
    kind: 'breast' | 'testicular';
    last_checked: string | null;
    remind: boolean;
    due: boolean;
}

export interface SelfCheck {
    id: number;
    kind: 'breast' | 'testicular';
    checked_on: string;
    note: string | null;
}

export interface PromptCard {
    id: number;
    deck: string;
    text: string;
    user_id: number | null;
}
