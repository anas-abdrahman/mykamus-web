import { useForm } from '@inertiajs/react';

import Frame from '@/components/admin/Frame';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export default function Login() {
    const form = useForm({ email: '', password: '' });

    return (
        <Frame>
            <Card className="mx-auto w-full max-w-sm">
                <CardHeader>
                    <CardTitle>Log masuk</CardTitle>
                </CardHeader>
                <CardContent>
                    <form
                        className="grid gap-4"
                        onSubmit={(event) => {
                            event.preventDefault();
                            form.post('/admin/login');
                        }}
                    >
                        <div className="grid gap-2">
                            <Label htmlFor="email">E-mel</Label>
                            <Input
                                id="email"
                                type="email"
                                autoComplete="username"
                                required
                                value={form.data.email}
                                onChange={(event) => form.setData('email', event.target.value)}
                            />
                        </div>
                        <div className="grid gap-2">
                            <Label htmlFor="password">Kata laluan</Label>
                            <Input
                                id="password"
                                type="password"
                                autoComplete="current-password"
                                required
                                value={form.data.password}
                                onChange={(event) => form.setData('password', event.target.value)}
                            />
                        </div>
                        {form.errors.email && (
                            <Alert variant="destructive">
                                <AlertDescription>{form.errors.email}</AlertDescription>
                            </Alert>
                        )}
                        <Button disabled={form.processing}>Masuk</Button>
                    </form>
                </CardContent>
            </Card>
        </Frame>
    );
}
