import { createInertiaApp } from '@inertiajs/react';

import '../css/app.css';

void createInertiaApp({
    pages: './pages',
    serverHead: true,
    progress: { color: '#1265C8' },
});
