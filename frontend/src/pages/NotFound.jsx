import { Result, Button } from 'antd';
import { Link } from 'react-router-dom';
import { useEffect } from 'react';

const NotFound = () => {
  useEffect(() => {
    // 设置页面标题
    document.title = `Not Found - GeekEdu`;

    return () => {
      document.title = "GeekEdu在线知识付费平台";
    };
  }, []);
  return (
    <Result
      status="404"
      title="404"
      subTitle="抱歉，您访问的页面不存在"
      extra={
        <Button type="primary">
          <Link to="/">返回首页</Link>
        </Button>
      }
    />
  );
};

export default NotFound; 