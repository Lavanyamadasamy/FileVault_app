import { useState } from 'react';
import { useNavigate } from 'react-router-dom';

import '../styles/login.scss';

const Login = () => {
    const [email, setEmail] = useState('');
    const [password, setPassword] = useState('');
    const [errors, setErrors] = useState<{ email?: string; password?: string; general?: string; }>({});
    const navigate = useNavigate();
    const API_URL = import.meta.env.VITE_API_URL;
    const handleLogin = async () => {
        const newErrors: { email?: string; password?: string } = {};
        if (!email.trim()) newErrors.email = 'Email is required';
        if (!password.trim()) newErrors.password = 'Password is required';

        if (Object.keys(newErrors).length > 0) {
            setErrors(newErrors);
            return;
        }

        try {
            const response = await fetch(`${API_URL}/api/login`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ email, password }),
            });

            if (!response.ok) throw new Error('Login failed');

            const data = await response.json();
            localStorage.setItem('authToken', data.token);
            navigate('/dashboard');
        } catch (error) {
            setErrors({ email: '', password: '', general: 'Invalid credentials' });
        }
    };


    return (
        <div className="login-wrapper">
            <div className="login-card">
                <h2>Login</h2>

                <label>Email</label>
                <input
                    type="email"
                    placeholder="Enter your email"
                    value={email}
                    onChange={e => {
                        setEmail(e.target.value);
                        setErrors(prev => ({ ...prev, email: '' }));
                    }}
                />
                {errors.email && <p className="error">{errors.email}</p>}

                <label>Password</label>
                <input
                    type="password"
                    placeholder="Enter your password"
                    value={password}
                    onChange={e => {
                        setPassword(e.target.value);
                        setErrors(prev => ({ ...prev, password: '' }));
                    }}
                />
                {errors.password && <p className="error">{errors.password}</p>}

                {errors.general && <p className="error">{errors.general}</p>}

                <button
                    onClick={handleLogin}
                    disabled={!email.trim() || !password.trim()}
                    className={!email.trim() || !password.trim() ? 'disabled' : ''}
                >
                    Login
                </button>      </div>
        </div>
    );

};

export default Login;
