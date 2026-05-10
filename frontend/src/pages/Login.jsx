import { useState } from 'react';
import { Form, Input, Button, message, Card } from 'antd';
import { UserOutlined, LockOutlined } from '@ant-design/icons';
import { useNavigate, Link } from 'react-router-dom';
import api from '../utils/api';

function Login() {
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  const onFinish = async (values) => {
    try {
      setLoading(true);
      // 调用登录接口
      const response = await api.post('/auth/login', values);
      if (response.code === 0) {
        message.success('登录成功');
        // 登录成功后, 获取用户信息并判断角色, 导航到不同页面
        const userInfo = await api.get('/user/profile');

        // 保存用户信息到 localStorage
        localStorage.setItem('userInfo', JSON.stringify(userInfo.data));

        // 触发自定义事件，通知 App.jsx 更新用户信息
        window.dispatchEvent(new Event('userInfoChanged'));

        if (userInfo.data.role === 1) {
          navigate('/admin');
        } else {
          navigate('/courses');
        }
      } else {
        message.error(response.msg || '登录失败');
      }
    } catch (error) {
      console.error('登录失败:', error);
      message.error('登录失败，请检查邮箱和密码');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="flex items-center justify-center min-h-screen bg-linear-to-r from-blue-50 to-indigo-100">
      <div className="w-full mx-auto">
        <div className="text-center mb-6">
          <h1 className="text-3xl font-bold text-indigo-700 whitespace-nowrap">
            GeekEdu在线知识付费平台
          </h1>
          <p className="text-gray-600 mt-2">请登录以继续使用</p>
        </div>

        <Card className="w-full shadow-lg rounded-lg border-0" style={{ maxWidth: '320px', margin: '0 auto' }}>
          <h2 className="text-center text-2xl font-semibold mb-6 text-gray-700">用户登录</h2>
          <Form
            name="login"
            initialValues={{ remember: true }}
            onFinish={onFinish}
            layout="vertical"
            size="large"
            className="max-w-70 mx-auto"
          >
            <Form.Item
              name="username_or_email"
              rules={[
                { required: true, message: '请输入用户名或邮箱' },
                { type: 'username_or_email', message: '请输入有效的用户名或邮箱地址' }
              ]}
            >
              <Input
                prefix={<UserOutlined className="text-gray-400" />}
                placeholder="用户名或邮箱"
                className="rounded-md my-1"
              />
            </Form.Item>
            <Form.Item
              name="password"
              rules={[
                { required: true, message: '请输入密码' },
                { min: 6, message: '密码长度至少6位' },
                { max: 20, message: '密码长度最多20位' },
              ]}
            >
              <Input.Password
                prefix={<LockOutlined className="text-gray-400" />}
                placeholder="密码"
                className="rounded-md my-1"
              />
            </Form.Item>
            <Form.Item className="mt-6">
              <Button
                type="primary"
                htmlType="submit"
                loading={loading}
                block
                className="h-10 bg-indigo-600 hover:bg-indigo-700 border-0 rounded-md"
              >
                登录
              </Button>
            </Form.Item>

            <div className="text-center">
              <Link to="/register" className="text-indigo-600 hover:text-indigo-800">
                没有账号？立即注册
              </Link>
            </div>
          </Form>
        </Card>
      </div>
    </div >
  );
}

export default Login;