import { useEffect, useRef, useState } from 'react';
import {
    BufferAttribute,
    BufferGeometry,
    DirectionalLight,
    GridHelper,
    HemisphereLight,
    Mesh,
    MeshStandardMaterial,
    PerspectiveCamera,
    Scene,
    WebGLRenderer,
} from 'three';
import { OrbitControls } from 'three/addons/controls/OrbitControls.js';
import { useT } from '../lang';

export default function ModelViewer({ url, colors, groups }: { url: string; colors: string[]; groups: number[] }) {
    const t = useT();
    const container = useRef<HTMLDivElement>(null);
    const materials = useRef<MeshStandardMaterial[]>([]);
    const layout = groups.join();
    const redraw = useRef<() => void>(() => {});
    const palette = colors.join();
    const [state, setState] = useState<'loading' | 'ready' | 'failed'>('loading');

    useEffect(() => {
        const element = container.current;
        if (!element) return;

        const abort = new AbortController();
        let renderer: WebGLRenderer;
        try {
            renderer = new WebGLRenderer({ antialias: true, alpha: true });
        } catch {
            setState('failed');
            return;
        }
        renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
        element.appendChild(renderer.domElement);

        const scene = new Scene();
        const camera = new PerspectiveCamera(40, 1, 0.1, 10_000);
        const controls = new OrbitControls(camera, renderer.domElement);
        const counts = layout.split(',').map(Number);
        const surfaces = counts.map(() => new MeshStandardMaterial({ roughness: 0.65, flatShading: true }));
        materials.current = surfaces;
        const light = new DirectionalLight(0xffffff, 2);
        light.position.set(1, 2, 1.5);
        scene.add(new HemisphereLight(0xffffff, 0x9a948c, 2), light);

        const render = () => renderer.render(scene, camera);
        redraw.current = render;
        controls.addEventListener('change', render);

        const resize = new ResizeObserver(() => {
            const { clientWidth: width, clientHeight: height } = element;
            if (width === 0 || height === 0) return;
            renderer.setSize(width, height);
            camera.aspect = width / height;
            camera.updateProjectionMatrix();
            render();
        });
        resize.observe(element);

        const geometry = new BufferGeometry();
        let grid: GridHelper | undefined;

        async function load() {
            const response = await fetch(url, { signal: abort.signal });
            if (!response.ok) throw new Error(`The preview returned ${response.status}`);
            const positions = new Float32Array(await response.arrayBuffer());
            if (abort.signal.aborted) return;

            geometry.setAttribute('position', new BufferAttribute(positions, 3));
            geometry.rotateX(-Math.PI / 2);
            geometry.computeBoundingBox();
            const box = geometry.boundingBox!;
            geometry.translate(-(box.min.x + box.max.x) / 2, -box.min.y, -(box.min.z + box.max.z) / 2);
            geometry.computeBoundingSphere();
            const { center, radius } = geometry.boundingSphere!;

            if (surfaces.length === 1) {
                scene.add(new Mesh(geometry, surfaces[0]));
            } else {
                let start = 0;
                counts.forEach((triangles, index) => {
                    geometry.addGroup(start, triangles * 3, index);
                    start += triangles * 3;
                });
                scene.add(new Mesh(geometry, surfaces));
            }
            grid = new GridHelper(Math.ceil((radius * 3) / 10) * 10, Math.ceil((radius * 3) / 10), 0xa8a29e, 0xd6d3d1);
            scene.add(grid);
            controls.target.copy(center);
            camera.near = radius / 100;
            camera.far = radius * 50;
            camera.position.set(center.x + radius * 1.8, center.y + radius * 1.4, center.z + radius * 2.2);
            camera.updateProjectionMatrix();
            controls.update();
            render();
            setState('ready');
        }

        load().catch(() => {
            if (!abort.signal.aborted) setState('failed');
        });

        return () => {
            abort.abort();
            resize.disconnect();
            controls.dispose();
            geometry.dispose();
            grid?.dispose();
            surfaces.forEach((surface) => surface.dispose());
            renderer.dispose();
            renderer.domElement.remove();
        };
    }, [url, layout]);

    useEffect(() => {
        palette.split(',').forEach((color, index) => materials.current[index]?.color.set(color));
        redraw.current();
    }, [palette, state]);

    return (
        <div className="relative h-80 overflow-hidden rounded-lg border border-stone-200 bg-stone-100 sm:h-[28rem]">
            <div ref={container} className="absolute inset-0" aria-label={t('3D preview, drag to rotate')} role="img" />
            {state !== 'ready' && (
                <p className="absolute inset-0 grid place-items-center text-sm text-stone-600">
                    {t(state === 'loading' ? 'Loading preview…' : "The 3D preview couldn't be shown.")}
                </p>
            )}
        </div>
    );
}
