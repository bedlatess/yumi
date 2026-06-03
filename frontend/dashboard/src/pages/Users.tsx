import { useEffect, useState } from 'react';
import { getUsers, createUser, deleteUser } from '../services/api';
import { useI18n } from '../i18n/I18nContext';
import type { User } from '../types';

export default function Users() {
  const { t } = useI18n();
  const [users, setUsers] = useState<User[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [showCreate, setShowCreate] = useState(false);
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');

  const fetchUsers = async () => {
    try {
      const data = await getUsers();
      setUsers(data);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchUsers(); }, []);

  const handleCreate = async () => {
    if (!username || !password) return;
    setError('');
    try {
      await createUser(username, password);
      setUsername('');
      setPassword('');
      setShowCreate(false);
      fetchUsers();
    } catch (err: any) {
      setError(err.message);
    }
  };

  const handleDelete = async (user: User) => {
    if (!confirm(t('users.delete_confirm', { username: user.username }))) return;
    try {
      await deleteUser(user.id);
      fetchUsers();
    } catch (err: any) {
      setError(err.message);
    }
  };

  return (
    <div className="p-3 sm:p-4 lg:p-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between mb-6">
        <div>
          <h2 className="text-2xl font-bold text-white">{t('users.title')}</h2>
          <p className="text-gray-500 text-sm mt-1">{t('users.subtitle')}</p>
        </div>
        <button onClick={() => setShowCreate(true)} className="btn-primary w-full sm:w-auto">{t('users.add')}</button>
      </div>

      {error && (
        <div className="card mb-4 border-red-500/30 bg-red-500/5">
          <p className="text-red-400 text-sm">{error}</p>
        </div>
      )}

      {showCreate && (
        <div className="card mb-6">
          <h3 className="text-lg font-semibold text-white mb-4">{t('users.new_title')}</h3>
          <div className="space-y-3">
            <div>
              <label className="block text-sm text-gray-400 mb-1">{t('users.username')}</label>
              <input className="input-field" value={username} onChange={(e) => setUsername(e.target.value)} placeholder={t('users.username_placeholder')} />
            </div>
            <div>
              <label className="block text-sm text-gray-400 mb-1">{t('users.password')}</label>
              <input className="input-field" type="password" value={password} onChange={(e) => setPassword(e.target.value)} placeholder={t('users.password_placeholder')} />
            </div>
            <div className="flex flex-col gap-2 pt-2 sm:flex-row">
              <button onClick={handleCreate} className="btn-primary">{t('users.create')}</button>
              <button onClick={() => setShowCreate(false)} className="px-4 py-2 text-gray-400 hover:text-white">{t('users.cancel')}</button>
            </div>
          </div>
        </div>
      )}

      {loading ? (
        <div className="flex justify-center py-12">
          <div className="animate-spin w-8 h-8 border-2 border-primary-500 border-t-transparent rounded-full" />
        </div>
      ) : (
        <>
          <div className="space-y-3 md:hidden">
            {users.map((u) => (
              <div key={u.id} className="card">
                <div className="flex items-start justify-between gap-3">
                  <div className="min-w-0">
                    <div className="font-medium text-white break-words">{u.username}</div>
                    <div className="mt-1 text-xs text-gray-500">ID #{u.id} · {new Date(u.created_at).toLocaleDateString()}</div>
                  </div>
                  <button onClick={() => handleDelete(u)} className="shrink-0 text-xs text-gray-500 hover:text-red-400">{t('users.delete')}</button>
                </div>
              </div>
            ))}
            {users.length === 0 && <div className="card p-6 text-center text-sm text-gray-500">{t('users.empty')}</div>}
          </div>
          <div className="card hidden overflow-hidden md:block">
            <div className="overflow-x-auto">
              <table className="w-full min-w-[560px]">
            <thead>
              <tr className="text-left text-xs text-gray-500 uppercase border-b border-gray-800">
                <th className="p-3 font-medium">{t('users.table_id')}</th>
                <th className="p-3 font-medium">{t('users.table_username')}</th>
                <th className="p-3 font-medium">{t('users.table_created')}</th>
                <th className="p-3 font-medium"></th>
              </tr>
            </thead>
            <tbody>
              {users.map((u) => (
                <tr key={u.id} className="border-b border-gray-800/50 hover:bg-gray-800/30">
                  <td className="p-3 text-sm text-gray-500">{u.id}</td>
                  <td className="p-3 text-sm text-white">{u.username}</td>
                  <td className="p-3 text-sm text-gray-500">{new Date(u.created_at).toLocaleDateString()}</td>
                  <td className="p-3">
                    <button onClick={() => handleDelete(u)} className="text-xs text-gray-500 hover:text-red-400">{t('users.delete')}</button>
                  </td>
                </tr>
              ))}
              {users.length === 0 && (
                <tr><td colSpan={4} className="p-6 text-center text-gray-500 text-sm">{t('users.empty')}</td></tr>
              )}
            </tbody>
              </table>
            </div>
          </div>
        </>
      )}
    </div>
  );
}
