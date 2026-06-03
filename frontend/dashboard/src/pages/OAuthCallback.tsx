import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { addServerAndLogin } from '../services/api';

export default function OAuthCallback() {
  const [error, setError] = useState('');
  const navigate = useNavigate();

  useEffect(() => {
    const hash = window.location.hash.substring(1);
    const params = new URLSearchParams(hash);
    const token = params.get('token');
    if (!token) {
      setError('OAuth login failed. No token received.');
      return;
    }

    const baseUrl = localStorage.getItem('yumi_oauth_server') || window.location.origin;
    localStorage.removeItem('yumi_oauth_server');

    const name = new URL(baseUrl).hostname;
    addServerAndLogin(name, baseUrl, token);
    navigate('/', { replace: true });
  }, [navigate]);

  if (error) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-gray-950">
        <div className="text-center">
          <div className="text-red-400 text-lg mb-4">{error}</div>
          <a href="/login" className="text-primary-400 hover:text-primary-300">
            Back to login
          </a>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-950">
      <div className="text-center">
        <div className="animate-spin w-8 h-8 border-2 border-primary-500 border-t-transparent rounded-full mx-auto mb-4" />
        <p className="text-gray-400">Completing login...</p>
      </div>
    </div>
  );
}
