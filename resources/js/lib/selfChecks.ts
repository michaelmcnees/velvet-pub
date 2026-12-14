// Guidance adapted from the NHS website (nhs.uk), Crown copyright, under the Open Government Licence v3.0.
// It is general information, not medical advice.

export type SelfCheckKind = 'breast' | 'testicular';

export interface SelfCheckStep {
    title: string;
    body: string;
    seconds?: number;
}

export interface SelfCheckGuide {
    kind: SelfCheckKind;
    title: string;
    short: string;
    intro: string;
    when: string;
    steps: SelfCheckStep[];
    normal: string[];
    seeADoctor: string[];
    source: { label: string; href: string; reviewed: string };
}

export const selfCheckGuides: Record<SelfCheckKind, SelfCheckGuide> = {
    breast: {
        kind: 'breast',
        title: 'Breast & chest check',
        short: 'Breasts or chest',
        intro: 'Anyone can get breast cancer, whatever their gender. Checking about once a month helps you learn what’s normal for your body, so a change stands out.',
        when: 'Try it in the shower or lying down, when your skin is relaxed. If you have periods, a few days after one ends is a good time, as breasts change through the cycle.',
        steps: [
            {
                title: 'Look, arms down',
                body: 'In front of a mirror, let your arms rest by your sides. Look at the shape, size and skin of each breast or side of your chest, and at your nipples.',
                seconds: 30,
            },
            {
                title: 'Look, arms up',
                body: 'Raise both arms above your head and look again. Watch for dimpling or puckering, a change in shape, or a nipple that has pulled inwards.',
                seconds: 30,
            },
            {
                title: 'Feel each side',
                body: 'Using the flat of your fingers, move in small circles across the whole breast or side of your chest. Use light pressure, then firmer, but never so hard it hurts.',
                seconds: 60,
            },
            {
                title: 'Up to the collarbone',
                body: 'Keep the circles going up to your collarbone and across towards the middle of your chest.',
                seconds: 30,
            },
            {
                title: 'Into the armpit',
                body: 'Feel into each armpit, where breast tissue and lymph nodes sit, for any lump or swelling.',
                seconds: 30,
            },
            {
                title: 'Around the nipple',
                body: 'Feel around and over each nipple. Note any discharge you hadn’t noticed before, if you are not pregnant or breastfeeding.',
                seconds: 20,
            },
        ],
        normal: [
            'Breasts often feel different at different times, through the menstrual cycle, pregnancy, breastfeeding and menopause.',
            'One side can naturally be a little bigger than the other.',
        ],
        seeADoctor: [
            'A lump or swelling in the breast, chest or armpit',
            'Skin changes, like dimpling (orange-peel texture) or redness, which can be harder to see on black or brown skin',
            'A change in size or shape of one or both sides',
            'Discharge from a nipple, especially if it has blood in it',
            'A nipple that turns inwards, or a rash on or around it',
            'Pain in the breast or armpit that doesn’t go away',
            'Any change that isn’t normal for you',
        ],
        source: {
            label: 'NHS: How to check your breasts or chest',
            href: 'https://www.nhs.uk/tests-and-treatments/how-to-check-your-breasts-or-chest/',
            reviewed: 'July 2024',
        },
    },
    testicular: {
        kind: 'testicular',
        title: 'Testicle check',
        short: 'Testicles',
        intro: 'Anyone with testicles should check them about once a month, from puberty on. Testicular cancer is most common in younger adults, and it is much easier to treat when found early.',
        when: 'During or just after a warm bath or shower is best, when the scrotum is relaxed.',
        steps: [
            {
                title: 'Support the scrotum',
                body: 'Hold your scrotum in the palm of one hand, so you can feel each testicle on its own.',
                seconds: 15,
            },
            {
                title: 'Roll each testicle',
                body: 'Gently roll one testicle between your thumb and fingers. Feel for lumps, swelling, or any change in its size, weight or firmness. Then do the other.',
                seconds: 60,
            },
            {
                title: 'Find the epididymis',
                body: 'At the back of each testicle is a soft, coiled tube, the epididymis. It’s meant to be there. Get to know how it feels so you notice if it changes.',
                seconds: 30,
            },
            {
                title: 'Compare',
                body: 'Notice how today compares with last time. It’s the changes that matter most.',
                seconds: 15,
            },
        ],
        normal: [
            'Testicles should feel smooth and firm, but not hard.',
            'It’s common for one to be slightly bigger, or to hang lower, than the other.',
        ],
        seeADoctor: [
            'A lump or swelling in either testicle',
            'A testicle that is getting bigger',
            'A scrotum that feels heavy, firm or hard',
            'An ache or pain in your testicles or scrotum',
            'A lump, pain or change in the epididymis',
            'Any change that isn’t normal for you',
        ],
        source: {
            label: 'NHS: How to check your testicles',
            href: 'https://www.nhs.uk/tests-and-treatments/how-to-check-your-testicles/',
            reviewed: 'August 2024',
        },
    },
};

export function localToday() {
    const now = new Date();

    return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`;
}

export function sinceLastCheck(iso: string | null) {
    if (!iso) return 'Not checked yet';
    const days = Math.round((Date.parse(`${localToday()}T00:00:00Z`) - Date.parse(iso)) / 86_400_000);
    if (days <= 0) return 'Checked today';
    if (days === 1) return 'Checked yesterday';

    return `Checked ${days} days ago`;
}
