import { useState, useEffect } from 'react';
import { Layout, Menu, Avatar, Dropdown, theme } from 'antd';
import {
  UserOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  ReadOutlined,
  CarryOutOutlined,
  CreditCardOutlined,
  SettingOutlined,
  LogoutOutlined,
  BookOutlined,
  EditOutlined
} from '@ant-design/icons';
import { Outlet, Link, useNavigate, useLocation } from 'react-router-dom';
import './App.css';
import api from './utils/api';

const { Header, Sider, Content } = Layout;

function App() {
  const [collapsed, setCollapsed] = useState(false);
  const [userEmail, setUserEmail] = useState('');
  const [isAdmin, setIsAdmin] = useState(false);
  const [selectedKey, setSelectedKey] = useState('');
  const navigate = useNavigate();
  const location = useLocation();

  // 获取antd主题token，用于统一背景色
  const { token: { colorBgContainer } } = theme.useToken();

  // 获取本地存储的用户邮箱信息和角色信息
  useEffect(() => {
    const loadUserInfo = () => {
      const userInfoStr = localStorage.getItem('userInfo');
      if (userInfoStr) {
        try {
          const userInfo = JSON.parse(userInfoStr);
          setUserEmail(userInfo.email || '');
          setIsAdmin(userInfo.role === 1);
        } catch (error) {
          console.error('解析用户信息失败:', error);
        }
      } else {
        setUserEmail('');
        setIsAdmin(false);
      }
    };

    // 初始加载
    loadUserInfo();

    // 监听 storage 事件（跨标签页同步）
    window.addEventListener('storage', loadUserInfo);

    // 监听自定义事件（同一页面内的更新）
    window.addEventListener('userInfoChanged', loadUserInfo);

    return () => {
      window.removeEventListener('storage', loadUserInfo);
      window.removeEventListener('userInfoChanged', loadUserInfo);
    };
  }, []);

  // 侧边栏菜单配置项（路由映射）, 区分普通用户和管理员菜单
  const normalItems = [
    {
      key: '/courses',
      path: '/courses',
      icon: <ReadOutlined />,
      label: <Link to="/courses">课程列表</Link>,
    },
    {
      key: '/my-courses',
      path: '/my-courses',
      icon: <CarryOutOutlined />,
      label: <Link to="/my-courses">已购课程</Link>,
    },
  ]
  const adminItems = [
    {
      key: '/admin',
      path: '/admin',
      icon: <BookOutlined />,
      label: <Link to="/admin">我发布的课程</Link>,
    },
  ];

  const items = [];
  // 管理员额外展示【管理中心】分组
  if (isAdmin) {
    items.push({
      key: 'admin-group',
      label: '教师中心',
      icon: <SettingOutlined />,
      children: adminItems,
    });
  }
  // 所有用户都展示【课程中心】分组
  items.push({
    key: 'normal-group',
    label: '学员中心',
    icon: <UserOutlined />,
    children: normalItems,
  });

  // 自动匹配当前路由，高亮对应菜单项
  useEffect(() => {
    const matchItem = items
      .flatMap(group => group.children)
      .find(groupItem => groupItem.path === location.pathname);
    const matchKey = matchItem ? matchItem.key : null;
    setSelectedKey(matchKey || '');
  }, [location.pathname, isAdmin]);

  // 退出登录核心逻辑
  const handleLogout = async () => {
    try {
      // 调用后端登出接口，清除服务端Cookie-Token
      await api.post('/auth/logout');
    } catch (error) {
      console.error('登出请求失败:', error);
    } finally {
      // 清除本地用户信息 + 跳转登录页
      localStorage.removeItem('userInfo');
      navigate('/login');
    }
  };

  // 用户头像下拉菜单配置
  const userMenuItems = [
    {
      key: 'profile',
      icon: <UserOutlined />,
      label: '个人信息',
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: '退出登录',
      onClick: handleLogout,
    },
  ];

  return (
    <Layout style={{ height: '100vh', width: '100%', overflow: 'hidden' }}>
      {/* 左侧折叠侧边栏 */}
      <Sider
        trigger={null}
        collapsible
        collapsed={collapsed}
        theme="light"
        style={{ boxShadow: '0 2px 8px rgba(0, 0, 0, 0.15)' }}
      >
        <div className="p-2 flex justify-center items-center text-center overflow-hidden">
          <h2 className={`font-bold ${collapsed ? 'text-sm' : 'text-xl'}`}>
            GeekEdu
            {collapsed ? '' : <>{<br />}在线知识付费平台</>}
          </h2>
        </div>
        <Menu
          theme="light"
          mode="inline"
          selectedKeys={[selectedKey]}
          items={items}
          defaultOpenKeys={['admin-group', 'normal-group']}
        />
      </Sider>

      {/* 右侧主内容区（头部+内容） */}
      <Layout>
        {/* 顶部导航栏 */}
        <Header
          style={{
            padding: 0,
            background: colorBgContainer,
            boxShadow: '0 1px 4px rgba(0, 0, 0, 0.08)'
          }}
        >
          <div className="flex justify-between items-center px-4">
            {/* 侧边栏折叠/展开按钮 */}
            <div
              onClick={() => setCollapsed(!collapsed)}
              className="text-xl cursor-pointer"
            >
              {collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
            </div>

            {/* 用户头像下拉菜单 */}
            <div className="flex items-center">
              {userEmail ? (
                <Dropdown menu={{ items: userMenuItems }} placement="bottomRight">
                  <div className="flex items-center cursor-pointer">
                    <Avatar
                      icon={<UserOutlined />}
                      style={{ marginRight: '8px', backgroundColor: '#87d068' }}
                    />
                    <span>{userEmail}</span>
                  </div>
                </Dropdown>
              ) : (
                <>
                  <span className="text-blue-500 cursor-pointer" onClick={() => navigate('/login')}>登录</span>
                  <span className="text-gray-400 mx-1.5">|</span>
                  <span className="text-blue-500 cursor-pointer" onClick={() => navigate('/register')}>注册</span>
                </>
              )}
            </div>
          </div>
        </Header>

        {/* 子路由内容渲染区 */}
        <Content
          style={{
            margin: '24px 16px',
            padding: 24,
            background: colorBgContainer,
            borderRadius: 8,
            minHeight: 280,
            overflow: 'auto'
          }}
        >
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
}

export default App;