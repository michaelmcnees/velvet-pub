// Velvet's own library of positions and intimacy guides, written for Velvet. Descriptions use
// "giver" and "receiver" or "the person on top" so they fit any couple.

export type Glyph = 'face' | 'top' | 'behind' | 'side' | 'seated' | 'standing' | 'oral' | 'hands';

export type Mood = 'slow' | 'close' | 'playful' | 'intense' | 'lazy' | 'adventurous';

export interface Position {
    slug: string;
    name: string;
    aka?: string;
    glyph: Glyph;
    effort: 1 | 2 | 3;
    moods: Mood[];
    summary: string;
    how: string[];
    tips: string[];
}

export interface Guide {
    slug: string;
    title: string;
    minutes: number;
    moods: Mood[];
    summary: string;
    sections: { heading: string; body: string }[];
}

export const moodLabels: Record<Mood, string> = {
    slow: 'Slow',
    close: 'Close',
    playful: 'Playful',
    intense: 'Intense',
    lazy: 'Lazy',
    adventurous: 'Adventurous',
};

export const effortLabels = { 1: 'Easy', 2: 'Some effort', 3: 'Athletic' } as const;

export const positions: Position[] = [
    {
        slug: 'face-to-face',
        name: 'Face to face',
        aka: 'Missionary',
        glyph: 'face',
        effort: 1,
        moods: ['close', 'slow'],
        summary: 'The classic for a reason: eye contact, kissing and full-body closeness.',
        how: [
            'The receiver lies on their back, knees bent or legs open.',
            'The giver lies over them, weight on forearms or hands.',
            'Keep bodies close and move slowly to start.',
        ],
        tips: [
            'A pillow under the receiver’s hips changes the angle completely.',
            'Receiver wrapping their legs around the giver pulls you closer.',
        ],
    },
    {
        slug: 'closer-alignment',
        name: 'Close alignment',
        aka: 'Coital alignment technique',
        glyph: 'face',
        effort: 1,
        moods: ['slow', 'close'],
        summary: 'A variation on face to face that trades thrusting for a slow rocking grind.',
        how: [
            'Start face to face, then the giver slides a few inches further up the receiver’s body.',
            'Bodies stay pressed together, pelvis to pelvis.',
            'Rock together rather than thrusting, keeping steady contact.',
        ],
        tips: ['Rhythm beats speed here. Find one you both like and keep it.', 'Great for building slowly.'],
    },
    {
        slug: 'on-top',
        name: 'On top',
        aka: 'Cowgirl / cowboy',
        glyph: 'top',
        effort: 2,
        moods: ['playful', 'intense'],
        summary: 'The person on top sets the pace, depth and angle.',
        how: [
            'One partner lies on their back.',
            'The other straddles their hips, knees on the bed.',
            'Rock, grind or lift up and down, leaning forward or back to change the angle.',
        ],
        tips: [
            'Leaning forward onto hands brings faces together for kissing.',
            'The partner underneath has hands free for touching.',
        ],
    },
    {
        slug: 'reverse-on-top',
        name: 'Reverse on top',
        aka: 'Reverse cowgirl / cowboy',
        glyph: 'top',
        effort: 2,
        moods: ['playful', 'adventurous'],
        summary: 'On top, facing away: a different view and a different angle.',
        how: [
            'One partner lies on their back.',
            'The other straddles them facing their feet.',
            'Lean forward or back to find the angle that feels best.',
        ],
        tips: ['Go slowly at first; the angle is less forgiving than facing forward.'],
    },
    {
        slug: 'from-behind',
        name: 'From behind',
        aka: 'Doggy style',
        glyph: 'behind',
        effort: 2,
        moods: ['intense', 'playful'],
        summary: 'Deep and primal, with easy reach for extra touch.',
        how: [
            'The receiver kneels on all fours.',
            'The giver kneels behind them.',
            'The receiver dropping onto forearms changes the angle and depth.',
        ],
        tips: [
            'Talk about depth: it can be a lot. The receiver can rock back to control it.',
            'A wand or hand reaching around adds a lot.',
        ],
    },
    {
        slug: 'lazy-from-behind',
        name: 'Lying from behind',
        aka: 'Prone / lazy dog',
        glyph: 'behind',
        effort: 1,
        moods: ['lazy', 'close'],
        summary: 'The receiver lies flat on their front; snug, low effort and very close.',
        how: [
            'The receiver lies face down, maybe with a pillow under their hips.',
            'The giver lies over them, weight on their forearms.',
            'Small, slow movements go a long way.',
        ],
        tips: ['Legs together makes it tighter; apart gives more room.'],
    },
    {
        slug: 'spooning',
        name: 'Spooning',
        glyph: 'side',
        effort: 1,
        moods: ['lazy', 'close', 'slow'],
        summary: 'Both on your sides, one behind the other. Perfect for mornings and tired nights.',
        how: [
            'Lie on your sides, the giver behind the receiver.',
            'The receiver lifts their top leg slightly or draws their knees up.',
            'Move slowly; this one is about closeness more than pace.',
        ],
        tips: ['The giver’s free hand can reach around to touch.', 'Easy to stay joined and just hold each other.'],
    },
    {
        slug: 'face-to-face-side',
        name: 'Side by side',
        glyph: 'side',
        effort: 1,
        moods: ['close', 'slow'],
        summary: 'Facing each other on your sides, legs intertwined.',
        how: ['Lie on your sides facing each other.', 'Wrap the top legs around each other to get close.'],
        tips: ['Shallow and intimate. Good for long, slow sessions with lots of kissing.'],
    },
    {
        slug: 'lotus',
        name: 'Lotus',
        glyph: 'seated',
        effort: 2,
        moods: ['close', 'slow'],
        summary: 'Seated and wrapped around each other, chest to chest.',
        how: [
            'One partner sits cross-legged or with legs out.',
            'The other sits in their lap, legs wrapped around their waist.',
            'Rock together, holding each other close.',
        ],
        tips: ['Sync your breathing. It is surprisingly intense.', 'Lean against a headboard for back support.'],
    },
    {
        slug: 'chair',
        name: 'Seated on a chair',
        glyph: 'seated',
        effort: 2,
        moods: ['playful', 'adventurous'],
        summary: 'One sits, the other straddles. Good for leaving the bedroom.',
        how: [
            'One partner sits on a sturdy armless chair or the edge of the bed.',
            'The other straddles them, facing towards or away.',
            'Feet on the floor give the person on top leverage.',
        ],
        tips: ['Check the chair is sturdy first.'],
    },
    {
        slug: 'edge-of-bed',
        name: 'Edge of the bed',
        glyph: 'standing',
        effort: 2,
        moods: ['intense', 'playful'],
        summary: 'The receiver lies back at the edge; the giver stands or kneels.',
        how: [
            'The receiver lies on their back with hips at the edge of the bed.',
            'The giver stands or kneels between their legs.',
            'Legs can rest on the giver’s shoulders or hips.',
        ],
        tips: ['Bed height matters; kneel on a pillow if it’s too low.'],
    },
    {
        slug: 'butterfly',
        name: 'Butterfly',
        glyph: 'standing',
        effort: 2,
        moods: ['intense'],
        summary: 'Edge of the bed with the receiver’s legs raised on the giver’s shoulders.',
        how: [
            'The receiver lies at the edge of the bed, hips lifted on a pillow.',
            'The giver stands and rests the receiver’s legs on their shoulders.',
        ],
        tips: ['Deep, so start slow and check in.'],
    },
    {
        slug: 'standing',
        name: 'Standing',
        glyph: 'standing',
        effort: 3,
        moods: ['adventurous', 'intense'],
        summary: 'Up against a wall or face to face. Spontaneous and hot, if a little athletic.',
        how: [
            'Face each other, or the receiver faces a wall.',
            'The receiver can lift one leg onto a step or the giver’s hip.',
            'Use the wall for support.',
        ],
        tips: ['Height differences matter: a step or stair evens things out.'],
    },
    {
        slug: 'scissors',
        name: 'Scissors',
        glyph: 'side',
        effort: 2,
        moods: ['playful', 'close'],
        summary: 'Legs interlocked, pressing together. Great for vulva-to-vulva and grinding.',
        how: [
            'Lie or sit facing each other and slide your legs between each other’s like scissors.',
            'Press together and grind, using hands for leverage.',
        ],
        tips: ['A pillow under someone’s hip helps line things up.', 'Lube makes it glide.'],
    },
    {
        slug: 'sixty-nine',
        name: 'Sixty-nine',
        glyph: 'oral',
        effort: 2,
        moods: ['playful', 'intense'],
        summary: 'Oral for both at once.',
        how: ['Lie head to toe, either on your sides or one on top.', 'On your sides is the easiest on necks.'],
        tips: ['Take turns if concentrating on both at once is too much.'],
    },
    {
        slug: 'oral-lying-back',
        name: 'Oral, lying back',
        glyph: 'oral',
        effort: 1,
        moods: ['slow', 'lazy'],
        summary: 'The receiver lies back and relaxes; the giver settles between their legs.',
        how: [
            'The receiver lies on their back with a pillow under their hips.',
            'The giver lies on their front between the receiver’s legs.',
        ],
        tips: ['Start slow and broad, then focus in. Ask what feels good.'],
    },
    {
        slug: 'oral-sitting-on-face',
        name: 'Oral from above',
        aka: 'Face sitting',
        glyph: 'oral',
        effort: 2,
        moods: ['intense', 'adventurous'],
        summary: 'The receiver kneels over the giver’s face and controls the pressure.',
        how: [
            'The giver lies on their back.',
            'The receiver kneels over their face, holding a headboard or wall.',
            'The receiver controls how much weight to lower.',
        ],
        tips: ['Agree on a tap signal for “come up for air”.'],
    },
    {
        slug: 'mutual-touch',
        name: 'Mutual touch',
        glyph: 'hands',
        effort: 1,
        moods: ['slow', 'close', 'lazy'],
        summary: 'Hands only, for both. Underrated, low-pressure and a great way to learn each other.',
        how: [
            'Lie side by side or facing each other.',
            'Touch each other at the same time, or take turns.',
            'Guide each other’s hands to show what you like.',
        ],
        tips: ['Lube helps a lot.', 'Try watching each other touch yourselves first.'],
    },
];

export const guides: Guide[] = [
    {
        slug: 'sensate-focus',
        title: 'Sensate focus',
        minutes: 6,
        moods: ['slow', 'close'],
        summary: 'A touch exercise that takes the pressure off, used by sex therapists to rebuild connection.',
        sections: [
            {
                heading: 'The idea',
                body: 'You take turns touching each other with one rule: no goal. Not arousal, not orgasm, just noticing what touch feels like. Taking the goal away takes the pressure away.',
            },
            {
                heading: 'How to do it',
                body: 'Set aside 20 to 30 minutes. One of you lies down while the other touches them slowly, anywhere except breasts and genitals at first. Notice temperature, texture and pressure. Swap halfway.',
            },
            {
                heading: 'Over a few sessions',
                body: 'Once the first stage feels easy, include breasts and genitals, still without aiming for anything. Later, the person being touched can guide the other’s hand. Only move on when you both want to.',
            },
            {
                heading: 'Talk after',
                body: 'Share one thing you enjoyed and one thing you noticed. Keep it curious, not critical.',
            },
        ],
    },
    {
        slug: 'talking-about-desires',
        title: 'Talking about what you want',
        minutes: 5,
        moods: ['close'],
        summary: 'How to bring up a fantasy or a change without it feeling like a critique.',
        sections: [
            {
                heading: 'Pick the moment',
                body: 'Not mid-sex and not straight after a disappointing night. A relaxed walk, a long drive or lying in bed on a lazy morning works better.',
            },
            {
                heading: 'Lead with what works',
                body: 'Start with something you love about your sex life, then add the wish: “I love it when you…, and I’ve been wondering about…”.',
            },
            {
                heading: 'Make it easy to say no',
                body: 'Ask, don’t pitch. A “no” or “not yet” is useful information, not rejection. The yes, no, maybe game in Velvet is a gentle way to share wishes where only shared yeses show.',
            },
            {
                heading: 'Start small',
                body: 'Try a small version first and talk about how it felt afterwards.',
            },
        ],
    },
    {
        slug: 'consent-check-ins',
        title: 'Check-ins and safewords',
        minutes: 4,
        moods: ['adventurous', 'intense'],
        summary: 'Simple ways to keep things hot and safe as you try new things.',
        sections: [
            {
                heading: 'Traffic lights',
                body: 'Green means keep going, yellow means slow down or check in, red means stop now, no questions. Easy to remember, even in the moment.',
            },
            {
                heading: 'Non-verbal signals',
                body: 'If talking is hard (gagged, or mouth busy), agree on a tap-out, like three taps, or dropping something held in the hand.',
            },
            {
                heading: 'Check in without killing the mood',
                body: 'A whispered “more?” or “like this?” keeps the energy up and gives your partner an easy way to steer.',
            },
            {
                heading: 'Consent can change',
                body: 'A yes to something before doesn’t mean yes tonight, and anyone can change their mind partway through.',
            },
        ],
    },
    {
        slug: 'aftercare',
        title: 'Aftercare',
        minutes: 3,
        moods: ['close', 'slow'],
        summary: 'What you do after sex matters as much as what came before.',
        sections: [
            {
                heading: 'Why it matters',
                body: 'After intense sex, or any sex, people can feel tender, floaty or a little low. Aftercare helps you both land.',
            },
            {
                heading: 'Ideas',
                body: 'Cuddling, water and a snack, a warm cloth, a blanket, gentle words, a shower together, or just lying quietly. Ask what your partner likes; it’s different for everyone.',
            },
            {
                heading: 'The next day',
                body: 'A quick “last night was great, how are you feeling about it?” closes the loop.',
            },
        ],
    },
    {
        slug: 'slow-build',
        title: 'The slow build',
        minutes: 4,
        moods: ['slow', 'intense'],
        summary: 'Edging and teasing for bigger, longer-lasting pleasure.',
        sections: [
            {
                heading: 'What it is',
                body: 'Bringing yourself or your partner close to orgasm, then easing off, and repeating. The build-up usually makes the finish much stronger.',
            },
            {
                heading: 'How',
                body: 'Go until about a seven out of ten, then slow down or switch to something gentler until things settle. Repeat two or three times before letting go.',
            },
            {
                heading: 'Make it a game',
                body: 'Use a timer, take turns being in charge of when to stop, or pair it with a toy on its lowest setting.',
            },
        ],
    },
    {
        slug: 'massage',
        title: 'Sensual massage',
        minutes: 5,
        moods: ['slow', 'close', 'lazy'],
        summary: 'A simple routine that works as foreplay or on its own.',
        sections: [
            {
                heading: 'Set up',
                body: 'Warm room, towel underneath, warm oil in your hands first. Massage oil isn’t lube; don’t use oil with latex condoms.',
            },
            {
                heading: 'Start broad',
                body: 'Long, slow strokes up the back with both hands, then shoulders, arms and legs. Keep one hand on them at all times.',
            },
            {
                heading: 'Tease',
                body: 'Work closer to the inner thighs, then move away again. The anticipation is the point.',
            },
        ],
    },
    {
        slug: 'lube-and-toy-care',
        title: 'Lube and toy care',
        minutes: 4,
        moods: ['playful'],
        summary: 'Which lube goes with what, and how to keep toys clean.',
        sections: [
            {
                heading: 'Water-based',
                body: 'Works with everything, including condoms and silicone toys. Easy to clean up, but can dry out, so reapply.',
            },
            {
                heading: 'Silicone-based',
                body: 'Long-lasting and great in the shower. Safe with condoms, but can damage silicone toys, so test a small spot or use water-based with them.',
            },
            {
                heading: 'Oil-based',
                body: 'Nice for massage, but it breaks down latex condoms.',
            },
            {
                heading: 'Cleaning toys',
                body: 'Follow the maker’s care notes (you can store them in Velvet’s toy box). Most body-safe silicone, glass and steel toys clean with warm water and mild unscented soap. Let them dry before storing.',
            },
        ],
    },
    {
        slug: 'mismatched-desire',
        title: 'When desire doesn’t match',
        minutes: 5,
        moods: ['close'],
        summary: 'Most couples want sex at different rates sometimes. Here’s how to handle it kindly.',
        sections: [
            {
                heading: 'It’s normal',
                body: 'Desire shifts with stress, health, sleep, hormones and life. A gap isn’t a sign something’s broken.',
            },
            {
                heading: 'Spontaneous and responsive desire',
                body: 'Some people feel desire out of the blue; others only feel it once things get going. If that’s one of you, starting with touch, without pressure, can let desire catch up.',
            },
            {
                heading: 'Widen the menu',
                body: 'Intimacy isn’t only intercourse. Make-outs, massage, mutual touch or a shower together all count.',
            },
            {
                heading: 'Get support',
                body: 'If it’s causing real distress, a sex therapist or doctor can help. That is a strong move, not a failure.',
            },
        ],
    },
];

export function findItem(slug: string): { position?: Position; guide?: Guide } {
    return { position: positions.find((item) => item.slug === slug), guide: guides.find((item) => item.slug === slug) };
}
