import _ from "lodash";
import SaveIcon from "@mui/icons-material/SaveRounded";
import { Suspense, useCallback } from "react";
import { useParams } from "react-router-dom";
import Controller from "@/components/Controller";
import Form from "@/components/Form";
import ImageUpload from "@/components/ImageUpload";
import Loading from "@/components/Loading";
import { form } from "@/config";
import useLoad from "@/hooks/useLoad";
import Layout from "@/layouts/Layout";
import { useStore } from "@/stores";
import type { Member } from "@/stores/member";

const MemberForm = () => {
  const id = _.toNumber(useParams().id);
  const getMember = useStore((state) => state.getMember);

  useLoad(`member:${id}`, () => getMember(id));
  const member = useStore((state) => state.member);
  const updateMember = useStore((state) => state.updateMember);
  const uploadMemberImage = useStore((state) => state.uploadMemberImage);

  const onUpdate = useCallback(
    (data: Member) => {
      updateMember(id, data);
    },
    [id, updateMember],
  );

  // 取得に失敗したとき(理由は通知に出ている)
  if (!member) return null;

  return (
    <>
      <Controller items={[{ id: "member", text: "保存", icon: <SaveIcon /> }]} />
      <ImageUpload label="立ち絵を選ぶ" url={member.image_url} onUpload={(file) => uploadMemberImage(id, file)} />
      {/* 立ち絵はフォームの外で差し替えるので渡さない(渡すと、差し替えたときに入力途中の内容が戻ってしまう) */}
      <Form id="member" items={form.member()} data={_.omit(member, "image_url")} onSubmit={onUpdate} />
    </>
  );
};

export const MemberDetailPage = () => (
  <Layout title="メンバーの編集">
    <Suspense fallback={<Loading />}>
      <MemberForm />
    </Suspense>
  </Layout>
);

export default MemberDetailPage;
