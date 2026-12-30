self.addEventListener('push', (event) => {
    const { title, body, path } = event.data.json();
    event.waitUntil(self.registration.showNotification(title, { body, icon: '/icon-192.png', data: { path } }));
});

self.addEventListener('notificationclick', (event) => {
    event.notification.close();
    const url = new URL(event.notification.data.path, self.location.origin).href;
    event.waitUntil(
        self.clients.matchAll({ type: 'window' }).then((windows) => {
            const open = windows.find((window) => window.url === url);
            return open ? open.focus() : self.clients.openWindow(url);
        }),
    );
});
