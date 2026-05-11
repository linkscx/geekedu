import { useEffect, useState } from "react";
import { useParams, useNavigate } from "react-router-dom";
import React from 'react';
import { Breadcrumb, Card, Col, Row, Image, message, Menu, Switch, Button, Spin } from 'antd';
import api from '../../utils/api';
import { ReadOutlined, EditOutlined, PlusOutlined } from '@ant-design/icons';
import ReactPlayer from 'react-player'
import BuyModal from '../../components/BuyModal';
import CreateOrEditCourseModal from '../../components/CreateOrEditCourseModal';
import QuestionModal from '../../components/QuestionModal';
import './index.css'


const CourseDetail = () => {
  const navigate = useNavigate();
  const { course_id } = useParams();
  const [course, setCourse] = useState(null);
  const [exist, setExist] = useState(true);
  const [expiration, setExpiration] = useState(null);
  const [isOwner, setIsOwner] = useState(false);
  const [videoUrls, setVideoUrls] = useState({});
  const [videoPaths, setVideoPaths] = useState([]);
  const [videoNames, setVideoNames] = useState([]);
  const [videoDurations, setVideoDurations] = useState({});
  const [currentVideo, setCurrentVideo] = useState('');
  const [showPlay, setShowPlay] = useState(false);
  const [playing, setPlaying] = useState(false);
  const [activeKey, setActiveKey] = useState('description');
  const [autoPlayNext, setAutoPlayNext] = useState(false);
  const [showEditModal, setShowEditModal] = useState(false);
  const [showBuyModal, setShowBuyModal] = useState(false);
  const [expirationLoading, setExpirationLoading] = useState(true);
  const [questions, setQuestions] = useState([]);
  const [questionsLoading, setQuestionsLoading] = useState(false);
  const [showQuestionModal, setShowQuestionModal] = useState(false);
  const [editingQuestion, setEditingQuestion] = useState(null);
  const [questionsLoaded, setQuestionsLoaded] = useState(false);
  const PermanentExpiration = new Date('0001-01-01T08:05:43');

  useEffect(() => {
    const fetchCourseDetail = async () => {
      try {
        const response = await api.get(`/courses/detail/${course_id}`);
        if (response.data) {
          setCourse(response.data);
          const video_names = response.data.video_name.split(',');
          const video_uids = response.data.video_uid.split(',');
          const video_suffix = response.data.video_suffix.split(',');
          const video_paths = video_uids.map((uid, index) => `${uid}.${video_suffix[index]}`);
          setVideoNames(video_names);
          setVideoPaths(video_paths);
          setCurrentVideo(video_names[0]);
        } else {
          setExist(false);
        }
      } catch (err) {
        console.error('获取课程详情失败:', err);
      }
    };

    fetchCourseDetail();
  }, [course_id]);

  // 获取视频时长
  const getVideoDuration = (url) => {
    return new Promise((resolve, reject) => {
      const video = document.createElement('video');
      video.preload = 'metadata';
      video.onloadedmetadata = () => {
        resolve(video.duration);
      };
      video.onerror = () => {
        reject(new Error('无法获取视频时长'));
      };
      video.src = url;
    });
  };

  // 格式化时长为 MM:SS 格式
  const formatDuration = (seconds) => {
    if (!seconds || isNaN(seconds)) return '00:00';
    const mins = Math.floor(seconds / 60);
    const secs = Math.floor(seconds % 60);
    return `${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
  };

  // 鉴权并获取视频URL
  useEffect(() => {
    const fetchVideoUrl = async () => {
      try {
        // 获取视频URL
        const response = await api.get('/video', {
          params: {
            course_id: parseInt(course_id),
          },
        });
        setExpirationLoading(false);
        if (response.data && response.data.file_name_to_url) {
          setIsOwner(response.data.is_owner)
          setExpiration(new Date(response.data.expires_at));
          setVideoUrls(response.data.file_name_to_url);
          // 获取所有视频的时长
          const durations = {};
          for (const [videoPath, url] of Object.entries(response.data.file_name_to_url)) {
            try {
              const duration = await getVideoDuration(url);
              durations[videoPath] = duration;
            } catch (err) {
              console.error(`获取视频 ${videoPath} 时长失败:`, err);
              durations[videoPath] = 0;
            }
          }
          setVideoDurations(durations);
        }
      } catch (err) {
        console.error('获取视频URL失败:', err);
      }
    };

    if (course) {
      fetchVideoUrl();
    }
  }, [course]);

  // 当切换到题目标签时加载题目列表
  useEffect(() => {
    const fetchQuestions = async () => {
      // 只在切换到题目标签且未加载过时才请求
      if (activeKey !== 'questions' || questionsLoaded) {
        return;
      }

      // 课程拥有者或已购买用户都可以查看题目
      if (!isOwner && (!expiration || expiration <= new Date())) {
        return;
      }

      setQuestionsLoading(true);
      try {
        const response = await api.get(`/courses/${course_id}/questions`);
        if (response.data) {
          setQuestions(response.data);
          setQuestionsLoaded(true);
        }
      } catch (err) {
        console.error('获取题目列表失败:', err);
        message.error('获取题目列表失败');
      } finally {
        setQuestionsLoading(false);
      }
    };

    fetchQuestions();
  }, [activeKey, questionsLoaded, isOwner, expiration, course_id]);

  useEffect(() => {
    // 加载中时的默认标题
    if (!course) {
      document.title = "课程详情 - 加载中...";
      return;
    }
    // 数据加载完成后，设置带课程名称的标题
    document.title = `课程详情 - ${course.title}`;

    return () => {
      document.title = "GeekEdu在线知识付费平台";
    };
  }, [course]);

  // 使用useEffect处理导航，避免在渲染过程中调用navigate
  useEffect(() => {
    if (!course && !exist) {
      navigate('/not-found');
    }
  }, [course, exist, navigate]);

  if (!course) {
    // 显示加载动画
    return (
      <div className="flex justify-center items-center h-[500px]">
        <Spin />
      </div>
    );
  }

  const Play = () => {
    const index = videoNames.indexOf(currentVideo);
    if (expiration && (expiration > new Date() || expiration.getTime() === PermanentExpiration.getTime()) && videoUrls[videoPaths[index]]) {
      message.success('权限验证通过, 即将播放');
      setShowPlay(true);
      setPlaying(true);
    } else {
      message.warning('未获得播放权限, 请购买课程后重试');
    }
  };

  // 处理编辑题目
  const handleEditQuestion = (question) => {
    setEditingQuestion(question);
    setShowQuestionModal(true);
  };

  // 处理创建题目
  const handleCreateQuestion = () => {
    setEditingQuestion(null);
    setShowQuestionModal(true);
  };

  // 题目操作成功后的回调
  const handleQuestionSuccess = async () => {
    setShowQuestionModal(false);
    setEditingQuestion(null);
    // 重新加载题目列表
    try {
      const response = await api.get(`/courses/${course_id}/questions`);
      if (response.data) {
        setQuestions(response.data);
      }
    } catch (err) {
      console.error('刷新题目列表失败:', err);
    }
  };

  const LeftCardContent = () => {
    if (activeKey === 'description') {
      return (
        <p className="text-[16px] text-gray-600 mt-5">{course.description}</p>
      );
    }
    if (activeKey === 'reviews') {
      return (
        <p className="text-[16px] text-gray-600 mt-5">暂无评价</p>
      );
    }
    if (activeKey === 'questions') {
      return <QuestionsList />;
    }
    return null;
  };

  const QuestionsList = () => {
    // 课程拥有者或已购买用户都可以查看题目
    if (!isOwner && (!expiration || expiration <= new Date())) {
      return (
        <div className="text-center py-10">
          <p className="text-gray-500">请购买课程后查看题目</p>
        </div>
      );
    }

    if (questionsLoading) {
      return (
        <div className="flex justify-center py-10">
          <Spin />
        </div>
      );
    }

    if (questions.length === 0) {
      return (
        <div className="text-center py-10">
          <p className="text-gray-500">暂无题目</p>
        </div>
      );
    }

    return (
      <div className="mt-5 space-y-4">
        {questions.map((question, index) => (
          <Card key={question.id} className="border border-gray-200">
            <div className="space-y-2">
              <div className="flex justify-between items-start">
                <div className="font-semibold text-[16px] flex-1">
                  {index + 1}. {question.title}
                </div>
                {isOwner && (
                  <Button
                    type="link"
                    size="small"
                    onClick={() => handleEditQuestion(question)}
                  >
                    编辑
                  </Button>
                )}
              </div>
              <div className="text-gray-600 text-[15px] whitespace-pre-wrap">
                {question.content}
              </div>
              {(question.type === '单选题' || question.type === '多选题') && (
                <div className="space-y-1 mt-3">
                  <div className="text-[15px]">A. {question.option_a}</div>
                  <div className="text-[15px]">B. {question.option_b}</div>
                  <div className="text-[15px]">C. {question.option_c}</div>
                  <div className="text-[15px]">D. {question.option_d}</div>
                </div>
              )}
              <div className="flex gap-2 mt-3">
                <span className="text-sm text-gray-500">类型: {question.type}</span>
                {question.language && question.language.length > 0 && (
                  <span className="text-sm text-gray-500">
                    语言: {question.language.join(', ')}
                  </span>
                )}
              </div>
            </div>
          </Card>
        ))}
      </div>
    );
  };


  return (
    <div>
      <div className="mb-4">
        <Breadcrumb
          items={[
            {
              href: '/courses',
              title: (
                <>
                  <ReadOutlined />
                  <span>课程列表</span>
                </>
              ),
            },
            {
              title: `课程详情 - ${course.title}`,
            },
          ]}
        />
      </div>

      <Card className="w-full border-0!">
        <Row gutter={24} className="h-[350px]">
          <Col span={12}>
            <div className="relative w-full h-full flex justify-center">
              {!showPlay ? (
                <>
                  <Image
                    src={course.cover_image || null}
                    className="rounded-2xl border border-gray-100 brightness-75"
                    fit="contain"
                    style={{ width: 600, maxWidth: '100%', height: 363 }}
                    preview={false}
                    fallback="/default_cover.png"
                  />
                  < div className="absolute inset-0 flex items-center justify-center">
                    <button className="bg-white/80 hover:bg-white/60 transition-opacity 
                      rounded-full px-8 py-3 flex items-center gap-2 cursor-pointer"
                      onClick={() => Play()}>
                      <span className="text-2xl">▶</span>
                      <span className="text-lg font-normal">播放</span>
                    </button>
                  </div>
                </>
              ) : (
                <>
                  <ReactPlayer
                    src={videoUrls[videoPaths[videoNames.indexOf(currentVideo)]]}
                    className="w-[600px] max-w-full h-[350px] rounded-2xl overflow-hidden"
                    width="100%"
                    height="100%"
                    controls={true}
                    fit="cover"
                    playing={playing}
                    onEnded={() => {
                      if (videoNames.indexOf(currentVideo) === videoNames.length - 1) {
                        setPlaying(false);
                        message.info('最后一个视频播放结束, 重新播放请选择视频');
                      } else if (autoPlayNext) {
                        message.success('视频播放完成, 自动播放下一个视频');
                        setCurrentVideo(videoNames[videoNames.indexOf(currentVideo) + 1]);
                        setPlaying(true);
                      } else {
                        setPlaying(false);
                      }
                    }}
                  />
                </>
              )}

            </div>
          </Col>
          <Col span={12}>
            <p className="text-2xl font-bold mb-2">{course.title}</p>
            <Card className="bg-gray-50! border-0!">
              <div className="-mx-2 -my-2 space-y-0.5">
                <div className="flex">
                  <span className="text-[16px] text-gray-500 w-20 inline-block">创建时间：</span>
                  <span className="text-[16px] text-gray-500">
                    {new Date(course.created_at).toLocaleString('zh-CN', {
                      year: 'numeric', month: 'long', day: 'numeric',
                      hour: '2-digit', minute: '2-digit', second: '2-digit'
                    })}
                  </span>
                </div>
                <div className="flex">
                  <span className="text-[16px] text-gray-500 w-20 inline-block">创建账号：</span>
                  <span className="text-[16px] text-gray-500">{course.created_by_name}</span>
                </div>
                <div className="flex">
                  <span className="text-[16px] text-gray-500 w-20 inline-block">视频数量：</span>
                  <span className="text-[16px] text-gray-500">{course.video_name.split(',').length}</span>
                </div>
                <div className="flex">
                  <span className="text-[16px] text-gray-500 w-20 inline-block">付款方式：</span>
                  <span className="text-[16px] text-gray-500">
                    {course.payment_methods.join('、')
                      .replace('monthly', '月付').replace('yearly', '年付').replace('lifetime', '永久')}
                  </span>
                </div>
                {course.payment_methods.includes('monthly') && (
                  <div className="flex">
                    <span className="text-[16px] text-gray-500 w-20 inline-block">月付价格：</span>
                    <span className="text-[16px] text-gray-500">¥{course.price_monthly}</span>
                  </div>
                )}
                {course.payment_methods.includes('yearly') && (
                  <div className="flex">
                    <span className="text-[16px] text-gray-500 w-20 inline-block">年付价格：</span>
                    <span className="text-[16px] text-gray-500">¥{course.price_yearly}</span>
                  </div>
                )}
                {course.payment_methods.includes('lifetime') && (
                  <div className="flex">
                    <span className="text-[16px] text-gray-500 w-20 inline-block">永久价格：</span>
                    <span className="text-[16px] text-gray-500">¥{course.price_lifetime}</span>
                  </div>
                )}
              </div>
            </Card>
            {!expirationLoading && <div className="flex items-center my-8">
              {!isOwner ?
                (
                  <>
                    {
                      expiration && expiration.getTime() === PermanentExpiration.getTime() ? (
                        <span className="ml-2 mt-5 text-green-500 text-sm">
                          已永久购买！
                        </span>
                      ) : (
                        <>
                          <Button
                            type="primary"
                            onClick={() => setShowBuyModal(true)}
                            className="bg-[#43c073]! border-[#43c073]! text-white text-[18px]! px-8! py-5! rounded-3xl!"
                          >
                            {expiration && expiration > new Date() ? '续费购买' : '立即购买'}
                          </Button>
                          {expiration && expiration > new Date() ? (
                            <span className="ml-2 mt-5 text-green-500 text-sm">
                              到期时间：{expiration.toLocaleString('zh-CN', {
                                year: 'numeric', month: '2-digit', day: '2-digit',
                                hour: '2-digit', minute: '2-digit', second: '2-digit'
                              })}
                            </span>
                          ) : (
                            <span className="ml-2 mt-5 text-orange-500 text-sm">未获得播放权限, 请购买课程</span>
                          )}
                        </>
                      )
                    }
                  </>
                ) : (
                  <>
                    <Button
                      type="primary"
                      onClick={() => setShowEditModal(true)}
                      className="bg-[#43c073]! border-[#43c073]! text-white text-[18px]! px-8! py-5! rounded-3xl!"
                    >
                      编辑课程
                    </Button>
                    <Button
                      icon={<EditOutlined />}
                      onClick={() => navigate(`/admin/questions/${course_id}`)}
                      className="ml-2 text-[18px]! px-8! py-5! rounded-3xl!"
                    >
                      管理题目
                    </Button>
                    <span className="ml-2 mt-5 text-green-500 text-sm">您是本课程的创建者</span>
                  </>
                )
              }
            </div>
            }
          </Col>
        </Row>
      </Card>

      <Row gutter={24} className="mt-2">
        <Col span={15}>
          <Card className="bg-gray-50! border-0! min-h-70 rounded-2xl! ml-5!">
            <Menu mode="horizontal" defaultSelectedKeys={['description']}
              className="detail-menu bg-gray-50! -ml-3! -mt-5! text-[17px]!"
              items={[
                {
                  key: 'description',
                  label: '课程详情',
                },
                {
                  key: 'reviews',
                  label: '课程评价',
                },
                {
                  key: 'questions',
                  label: '课程题目',
                }
              ]}
              onClick={({ key }) => {
                setActiveKey(key);
              }}
            />
            <LeftCardContent />
          </Card>
        </Col>
        <Col span={9}>
          <Card className="bg-gray-50! border-0! min-h-70 mr-5!">
            <div className="video-switcher">
              {/* Header */}
              <div className="flex justify-between items-center -mt-2 mb-4">
                <div>
                  <span className="text-[16px] font-semibold">播放列表</span>
                  <span className="ml-1 text-[12px] text-gray-500 font-mono">({videoNames.indexOf(currentVideo) + 1}/{videoNames.length})</span>
                </div>
                <div className="flex items-center">
                  <span className="text-sm mr-2 text-gray-500">自动连播</span>
                  <Switch checked={autoPlayNext} onChange={setAutoPlayNext} />
                </div>
              </div>

              {/* Video List */}
              <div className="video-list space-y-1.5 pl-2 pr-3 max-h-50 overflow-auto">
                {videoNames.map((video, index) => (
                  <div
                    key={video}
                    className={`video-item p-2.5 rounded-lg cursor-pointer transition-colors
                       ${currentVideo === video ? 'bg-blue-50 border border-blue-400' : 'hover:bg-gray-100 border border-gray-300'}`
                    }
                    onClick={() => {
                      setCurrentVideo(video);
                      Play();
                    }}
                  >
                    <div className="flex justify-between items-center">
                      <div className="text-[16px]">{video.replace(/\.[^/.]+$/, "")}</div>
                      {expiration && expiration > new Date() &&
                        <div className="text-[14px] text-gray-500">
                          {formatDuration(videoDurations[videoPaths[index]])}
                        </div>
                      }
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </Card>
        </Col>
      </Row>

      {isOwner ? (
        <>
          <CreateOrEditCourseModal
            visible={showEditModal}
            onCancel={() => setShowEditModal(false)}
            originCourseID={course_id}
          />
          <QuestionModal
            visible={showQuestionModal}
            onCancel={() => {
              setShowQuestionModal(false);
              setEditingQuestion(null);
            }}
            onSuccess={handleQuestionSuccess}
            editRecord={editingQuestion}
            courseId={parseInt(course_id)}
          />
        </>
      ) : (
        <BuyModal
          course={course}
          show={showBuyModal}
          onClose={() => setShowBuyModal(false)}
        />
      )
      }
    </div >
  );
}

export default CourseDetail;