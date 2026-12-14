import '../css/app.css';
import './types';
import { createInertiaApp } from '@inertiajs/react';
import { trackHistory } from './lib/history';

void createInertiaApp({
    serverHead: true,
    title: (title) => (title ? `${title} · Velvet` : 'Velvet'),
    progress: {
        color: '#E7B7A0',
    },
});

trackHistory();

if ('serviceWorker' in navigator && import.meta.env.PROD) {
    window.addEventListener('load', () => {
        void navigator.serviceWorker.register('/sw.js');
    });
}
